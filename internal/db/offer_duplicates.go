package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

// OfferDuplicate is an advisory possible-duplicate candidate: another
// complete offer in the same company with the same normalized title.
// Sources lists the distinct source names (or "Manual import") attached
// to the candidate so the user can judge before an explicit merge.
type OfferDuplicate struct {
	ID               int64
	Title            string
	Location         *string
	URL              *string
	OfferState       model.OfferState
	ApplicationState model.ApplicationState
	LastSeenAt       time.Time
	Sources          []string
}

// ListPossibleDuplicates returns other complete offers of the same
// company with the same normalized title. It only reads; nothing is
// merged or changed.
func ListPossibleDuplicates(ctx context.Context, q Querier, offerID int64) ([]OfferDuplicate, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT o.id, o.title, o.location, o.url, o.offer_state, o.application_state, o.last_seen_at
		FROM job_offers o
		WHERE o.id <> ?
		  AND o.incomplete_reason IS NULL
		  AND o.title_normalized <> ''
		  AND o.company_id IS NOT NULL
		  AND o.company_id = (SELECT company_id FROM job_offers WHERE id = ?)
		  AND o.title_normalized = (SELECT title_normalized FROM job_offers WHERE id = ?)
		ORDER BY o.last_seen_at DESC, o.id DESC`, offerID, offerID, offerID)
	if err != nil {
		return nil, fmt.Errorf("list possible duplicates of offer %d: %w", offerID, err)
	}
	out := []OfferDuplicate{}
	for rows.Next() {
		var d OfferDuplicate
		var location, url, offerState, appState sql.NullString
		var lastSeen string
		if err := rows.Scan(&d.ID, &d.Title, &location, &url, &offerState, &appState, &lastSeen); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan possible duplicates of offer %d: %w", offerID, err)
		}
		d.Location = strPtr(location)
		d.URL = strPtr(url)
		d.OfferState = model.OfferState(offerState.String)
		d.ApplicationState = model.ApplicationState(appState.String)
		d.LastSeenAt = parseTime(lastSeen)
		out = append(out, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}

	args := make([]any, 0, len(out))
	byID := make(map[int64]*OfferDuplicate, len(out))
	for i := range out {
		args = append(args, out[i].ID)
		byID[out[i].ID] = &out[i]
	}
	provRows, err := q.QueryContext(ctx,
		`SELECT p.offer_id, p.source_id, s.name
		 FROM job_offer_provenance p
		 LEFT JOIN sources s ON s.id = p.source_id
		 WHERE p.offer_id IN (`+placeholders(len(args))+`)
		 ORDER BY p.offer_id, p.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list duplicate candidate sources: %w", err)
	}
	defer provRows.Close()
	seen := make(map[int64]map[string]bool, len(out))
	for provRows.Next() {
		var candidateID int64
		var sourceID sql.NullInt64
		var name sql.NullString
		if err := provRows.Scan(&candidateID, &sourceID, &name); err != nil {
			return nil, fmt.Errorf("scan duplicate candidate sources: %w", err)
		}
		label := "Manual import"
		if sourceID.Valid {
			label = name.String
			if label == "" {
				label = fmt.Sprintf("Source %d", sourceID.Int64)
			}
		}
		if seen[candidateID] == nil {
			seen[candidateID] = map[string]bool{}
		}
		if seen[candidateID][label] {
			continue
		}
		seen[candidateID][label] = true
		if d := byID[candidateID]; d != nil {
			d.Sources = append(d.Sources, label)
		}
	}
	if err := provRows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Sources == nil {
			out[i].Sources = []string{}
		}
	}
	return out, nil
}
