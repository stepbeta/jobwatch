package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

// ErrContactNameRequired is returned when a contact is written with a blank
// name. The API rejects that earlier; the check keeps the table invariant
// true for every caller.
var ErrContactNameRequired = errors.New("contact name is required")

// Contact is one person the user talks to about an offer.
type Contact struct {
	ID        int64
	OfferID   int64
	Name      string
	Role      *string
	Link      *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ContactInput describes a new contact. Name is required; Role and Link are
// optional and stored as NULL when blank.
type ContactInput struct {
	Name string
	Role *string
	Link *string
}

// ContactUpdate changes an existing contact. A nil field is left unchanged;
// an empty Role or Link clears the stored value.
type ContactUpdate struct {
	Name *string
	Role *string
	Link *string
}

const contactColumns = `id, offer_id, name, role, link, created_at, updated_at`

func scanContact(row interface{ Scan(...any) error }) (Contact, error) {
	var c Contact
	var role, link, created, updated sql.NullString
	if err := row.Scan(&c.ID, &c.OfferID, &c.Name, &role, &link, &created, &updated); err != nil {
		return Contact{}, err
	}
	c.Role = strPtr(role)
	c.Link = strPtr(link)
	c.CreatedAt = parseNullTime(created)
	c.UpdatedAt = parseNullTime(updated)
	return c, nil
}

// cleanContactText trims s and returns nil for an empty result, so a blank
// optional field is never stored as an empty string.
func cleanContactText(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

// ListOfferContacts returns an offer's contacts in creation order.
func ListOfferContacts(ctx context.Context, q Querier, offerID int64) ([]Contact, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+contactColumns+`
		FROM offer_contacts WHERE offer_id = ? ORDER BY created_at, id`, offerID)
	if err != nil {
		return nil, fmt.Errorf("list contacts of offer %d: %w", offerID, err)
	}
	defer rows.Close()
	out := []Contact{}
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, fmt.Errorf("list contacts of offer %d: %w", offerID, err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetOfferContact returns one contact, enforcing that it belongs to the
// offer.
func GetOfferContact(ctx context.Context, q Querier, offerID, contactID int64) (Contact, error) {
	c, err := scanContact(q.QueryRowContext(ctx, `SELECT `+contactColumns+`
		FROM offer_contacts WHERE id = ? AND offer_id = ?`, contactID, offerID))
	if errors.Is(err, sql.ErrNoRows) {
		return Contact{}, ErrNotFound
	}
	if err != nil {
		return Contact{}, fmt.Errorf("get contact %d of offer %d: %w", contactID, offerID, err)
	}
	return c, nil
}

// CreateOfferContact stores a new contact on an offer. The offer must exist;
// the foreign key enforces it.
func CreateOfferContact(ctx context.Context, q Querier, offerID int64, in ContactInput, now time.Time) (Contact, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Contact{}, ErrContactNameRequired
	}
	res, err := q.ExecContext(ctx, `INSERT INTO offer_contacts(
		offer_id, name, role, link, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		offerID, name, nullStr(cleanContactText(in.Role)), nullStr(cleanContactText(in.Link)),
		model.FormatTime(now), model.FormatTime(now))
	if err != nil {
		return Contact{}, fmt.Errorf("create contact on offer %d: %w", offerID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Contact{}, fmt.Errorf("create contact on offer %d: %w", offerID, err)
	}
	return GetOfferContact(ctx, q, offerID, id)
}

// UpdateOfferContact applies a partial update and returns the stored row.
// Creation order and created_at never change, so the contact keeps its
// position.
func UpdateOfferContact(ctx context.Context, sqlDB *sql.DB, offerID, contactID int64,
	in ContactUpdate, now time.Time) (Contact, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return Contact{}, fmt.Errorf("begin update of contact %d: %w", contactID, err)
	}
	defer tx.Rollback()

	current, err := GetOfferContact(ctx, tx, offerID, contactID)
	if err != nil {
		return Contact{}, err
	}
	name := current.Name
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			return Contact{}, ErrContactNameRequired
		}
	}
	role := current.Role
	if in.Role != nil {
		role = cleanContactText(in.Role)
	}
	link := current.Link
	if in.Link != nil {
		link = cleanContactText(in.Link)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE offer_contacts
		SET name = ?, role = ?, link = ?, updated_at = ?
		WHERE id = ? AND offer_id = ?`,
		name, nullStr(role), nullStr(link), model.FormatTime(now), contactID, offerID); err != nil {
		return Contact{}, fmt.Errorf("update contact %d of offer %d: %w", contactID, offerID, err)
	}
	updated, err := GetOfferContact(ctx, tx, offerID, contactID)
	if err != nil {
		return Contact{}, err
	}
	if err := tx.Commit(); err != nil {
		return Contact{}, fmt.Errorf("commit update of contact %d: %w", contactID, err)
	}
	return updated, nil
}

// DeleteOfferContact removes one contact from an offer.
func DeleteOfferContact(ctx context.Context, q Querier, offerID, contactID int64) error {
	res, err := q.ExecContext(ctx,
		`DELETE FROM offer_contacts WHERE id = ? AND offer_id = ?`, contactID, offerID)
	if err != nil {
		return fmt.Errorf("delete contact %d of offer %d: %w", contactID, offerID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete contact %d of offer %d: %w", contactID, offerID, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
