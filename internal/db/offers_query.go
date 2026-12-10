package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/stepbeta/jobwatch/internal/classify"
	"github.com/stepbeta/jobwatch/internal/model"
)

// OfferQuery narrows QueryOffers. Zero values mean "no filter". Search
// matches the title by case-insensitive substring, and the description
// only when SearchIn is SearchInAll.
type OfferQuery struct {
	Search            string
	SearchIn          string
	ApplicationStates []model.ApplicationState
	OfferStates       []model.OfferState
	RemotePolicies    []model.RemotePolicy
	CompanyID         *int64
	HasApplication    bool     // application_state not in ('none', 'saved')
	IncompleteOnly    bool     // list only incomplete items; default excludes them
	Hidden            HideMode // visibility filter; default excludes hidden offers
	Sort              string
	// Order is "asc" or "desc". Empty keeps each sort's historical
	// direction, so callers that do not send it see unchanged ordering.
	Order  string
	Limit  int
	Offset int
}

// SearchIn values accepted by OfferQuery. The empty value and
// SearchInTitle both mean "match the title column only".
const (
	SearchInTitle = "title"
	SearchInAll   = "all"
)

// HideMode selects which offers a query returns by visibility. The zero
// value excludes hidden offers, so existing list callers stay focused.
type HideMode int

const (
	HideDefault HideMode = iota // hidden_at IS NULL
	HideInclude                 // hidden and visible offers
	HideOnly                    // hidden_at IS NOT NULL
)

// ValidSearchIn reports whether s is a supported search scope.
func ValidSearchIn(s string) bool {
	return s == "" || s == SearchInTitle || s == SearchInAll
}

// Sort values accepted by QueryOffers.
const (
	SortLastSeen    = "last_seen"
	SortFirstSeen   = "first_seen"
	SortRecentEvent = "recent_event"
	SortTitle       = "title"
	SortCompany     = "company"
	SortLocation    = "location"
	SortSaved       = "saved"
)

// Order values accepted by QueryOffers.
const (
	OrderAsc  = "asc"
	OrderDesc = "desc"
)

// ValidOfferSort reports whether s is a supported offer sort.
func ValidOfferSort(s string) bool {
	switch s {
	case SortLastSeen, SortFirstSeen, SortRecentEvent, SortTitle, SortCompany,
		SortLocation, SortSaved:
		return true
	}
	return false
}

// ValidOfferOrder reports whether s is a supported explicit order. The
// empty string is valid and means "use the sort's default direction".
func ValidOfferOrder(s string) bool {
	return s == "" || s == OrderAsc || s == OrderDesc
}

// OfferList is a page of offers plus the total number of matches.
type OfferList struct {
	Offers []OfferListItem
	Total  int
}

// QueryOffers returns offers matching f, ordered and paginated.
func QueryOffers(ctx context.Context, q Querier, f OfferQuery) (OfferList, error) {
	where, args := offerWhere(f)
	var total int
	if err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM job_offers o LEFT JOIN companies c ON c.id = o.company_id`+where, args...).Scan(&total); err != nil {
		return OfferList{}, fmt.Errorf("count offers: %w", err)
	}

	query := `SELECT COALESCE(c.name, ''), (SELECT MAX(e.occurred_at) FROM events e WHERE e.offer_id = o.id), ` +
		`COALESCE((SELECT GROUP_CONCAT(e.occurred_at, '|') FROM events e WHERE e.offer_id = o.id AND e.type = 'interview'), ''), ` +
		offerColumns("o.") + ` FROM job_offers o LEFT JOIN companies c ON c.id = o.company_id` + where +
		` ORDER BY ` + offerOrder(f.Sort, f.Order)
	qargs := append([]any{}, args...)
	if f.Limit > 0 {
		query += ` LIMIT ? OFFSET ?`
		qargs = append(qargs, f.Limit, f.Offset)
	}
	rows, err := q.QueryContext(ctx, query, qargs...)
	if err != nil {
		return OfferList{}, fmt.Errorf("list offers: %w", err)
	}
	defer rows.Close()

	out := OfferList{Offers: []OfferListItem{}, Total: total}
	for rows.Next() {
		var item OfferListItem
		var lastEvent sql.NullString
		var interviewDates string
		o, err := scanOffer(listScanner{
			rows:           rows,
			company:        &item.CompanyName,
			lastEvent:      &lastEvent,
			interviewDates: &interviewDates,
		})
		if err != nil {
			return OfferList{}, fmt.Errorf("list offers: %w", err)
		}
		item.JobOffer = o
		if lastEvent.Valid {
			t := parseTime(lastEvent.String)
			item.LastEventAt = &t
		}
		item.InterviewDates = parseInterviewDates(interviewDates)
		item.InterviewCount = len(item.InterviewDates)
		out.Offers = append(out.Offers, item)
	}
	return out, rows.Err()
}

// listScanner scans the three leading list columns (company name, last
// event time, interview dates) before the offer columns.
type listScanner struct {
	rows           *sql.Rows
	company        *string
	lastEvent      *sql.NullString
	interviewDates *string
}

func (l listScanner) Scan(dest ...any) error {
	return l.rows.Scan(append([]any{l.company, l.lastEvent, l.interviewDates}, dest...)...)
}

// parseInterviewDates splits the GROUP_CONCAT aggregate and returns the
// timestamps in chronological order. SQLite does not define the aggregate
// input order, so sorting here keeps the tooltip stable.
func parseInterviewDates(raw string) []time.Time {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "|")
	out := make([]time.Time, 0, len(parts))
	for _, part := range parts {
		out = append(out, parseTime(part))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

func offerWhere(f OfferQuery) (string, []any) {
	var b strings.Builder
	b.WriteString(" WHERE 1=1")
	var args []any
	if f.IncompleteOnly {
		b.WriteString(` AND o.incomplete_reason IS NOT NULL`)
	} else {
		b.WriteString(` AND o.incomplete_reason IS NULL`)
	}

	if s := strings.TrimSpace(f.Search); s != "" {
		// Plain-text search: every whitespace-separated term must match,
		// in any order. Title terms are folded through title_normalized
		// when they are alphanumeric; punctuation-bearing terms match the
		// raw title literally. Descriptions are opt-in and literal.
		var conds []string
		for _, term := range strings.Fields(s) {
			var titleCond, titleArg string
			if isAlnumTerm(term) {
				titleCond = `instr(o.title_normalized, ?) > 0`
				titleArg = model.NormalizeTitle(term)
			} else {
				titleCond = `instr(lower(o.title), lower(?)) > 0`
				titleArg = term
			}
			if f.SearchIn == SearchInAll {
				conds = append(conds, `(`+titleCond+` OR instr(lower(o.raw_text), lower(?)) > 0)`)
				args = append(args, titleArg, term)
			} else {
				conds = append(conds, titleCond)
				args = append(args, titleArg)
			}
		}
		b.WriteString(` AND ` + strings.Join(conds, ` AND `))
	}
	switch f.Hidden {
	case HideInclude:
		// no visibility predicate
	case HideOnly:
		b.WriteString(` AND o.hidden_at IS NOT NULL`)
	default:
		b.WriteString(` AND o.hidden_at IS NULL`)
	}
	if len(f.ApplicationStates) > 0 {
		b.WriteString(` AND o.application_state IN (` + placeholders(len(f.ApplicationStates)) + `)`)
		for _, s := range f.ApplicationStates {
			args = append(args, string(s))
		}
	}
	if len(f.OfferStates) > 0 {
		b.WriteString(` AND o.offer_state IN (` + placeholders(len(f.OfferStates)) + `)`)
		for _, s := range f.OfferStates {
			args = append(args, string(s))
		}
	}
	if len(f.RemotePolicies) > 0 {
		b.WriteString(` AND o.remote_policy IN (` + placeholders(len(f.RemotePolicies)) + `)`)
		for _, s := range f.RemotePolicies {
			args = append(args, string(s))
		}
	}
	if f.CompanyID != nil {
		b.WriteString(` AND o.company_id = ?`)
		args = append(args, *f.CompanyID)
	}
	if f.HasApplication {
		b.WriteString(` AND o.application_state NOT IN ('none', 'saved')`)
	}
	return b.String(), args
}

// isAlnumTerm reports whether term contains only letters and digits, so it
// can be matched against the accent-folded title_normalized column.
func isAlnumTerm(term string) bool {
	for _, r := range term {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func offerOrder(sortBy, order string) string {
	dir := offerSortDirection(sortBy, order)
	switch sortBy {
	case SortFirstSeen:
		return `o.first_seen_at ` + dir + `, o.id ` + dir
	case SortRecentEvent:
		return `COALESCE((SELECT MAX(e.occurred_at) FROM events e WHERE e.offer_id = o.id), o.updated_at) ` + dir + `, o.id ` + dir
	case SortTitle:
		return `o.title COLLATE NOCASE ` + dir + `, o.id ` + dir
	case SortCompany:
		return `COALESCE(c.name, '') COLLATE NOCASE ` + dir + `, o.title COLLATE NOCASE ` + dir + `, o.id ` + dir
	case SortLocation:
		return `COALESCE(o.location, '') COLLATE NOCASE ` + dir + `, o.id ` + dir
	case SortSaved:
		return `o.saved_at ` + dir + `, o.id ` + dir
	default:
		return `o.last_seen_at ` + dir + `, o.id ` + dir
	}
}

// offerSortDirection resolves an explicit order, or the historical
// direction of each sort when no order is supplied. Text sorts default
// to ascending; date and bookmark sorts default to descending.
func offerSortDirection(sortBy, order string) string {
	switch order {
	case OrderAsc:
		return "ASC"
	case OrderDesc:
		return "DESC"
	}
	switch sortBy {
	case SortTitle, SortCompany, SortLocation:
		return "ASC"
	default:
		return "DESC"
	}
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?, ", n), ", ")
}

// OfferUpdate is a partial update of an offer. nil fields are left
// unchanged; an empty Location clears the column. A non-nil Description
// replaces raw_text (empty stores no description), recomputes text_hash
// and appends a snapshot in the same transaction.
type OfferUpdate struct {
	ApplicationState *model.ApplicationState
	OfferState       *model.OfferState
	Location         *string
	Description      *string
	Hidden           *bool
}

// UpdateOfferFields applies u atomically and bumps updated_at. Offer
// fingerprints are not recomputed: location is a display/collision-bucket
// field, and the fingerprint stays stable for dedup. A description edit
// is versioned with a new snapshot row, exactly like a scan-captured
// description. A location or description edit re-derives the offer's
// remote policy fact; title and location affinity are not stored.
func UpdateOfferFields(ctx context.Context, sqlDB *sql.DB, id int64, u OfferUpdate, now time.Time) error {
	var sets []string
	var args []any
	if u.ApplicationState != nil {
		sets = append(sets, "application_state = ?")
		args = append(args, string(*u.ApplicationState))
		// saved_at is metadata for the saved state: entering it records
		// the server time, leaving it for any other state clears it.
		if *u.ApplicationState == model.AppSaved {
			sets = append(sets, "saved_at = ?")
			args = append(args, model.FormatTime(now))
		} else {
			sets = append(sets, "saved_at = NULL")
		}
	}
	if u.OfferState != nil {
		sets = append(sets, "offer_state = ?")
		args = append(args, string(*u.OfferState))
	}
	if u.Location != nil {
		sets = append(sets, "location = ?")
		var loc *string
		if *u.Location != "" {
			loc = u.Location
		}
		args = append(args, nullStr(loc))
	}
	if u.Description != nil {
		sets = append(sets, "raw_text = ?", "text_hash = ?")
		desc := strings.TrimSpace(*u.Description)
		var rawText, textHash *string
		if desc != "" {
			h := model.TextHash(desc)
			rawText, textHash = &desc, &h
		}
		args = append(args, nullStr(rawText), nullStr(textHash))
	}
	if u.Hidden != nil {
		sets = append(sets, "hidden_at = ?")
		if *u.Hidden {
			args = append(args, model.FormatTime(now))
		} else {
			args = append(args, nil)
		}
	}
	if len(sets) == 0 {
		return nil
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin offer %d update: %w", id, err)
	}
	defer tx.Rollback()

	var currentState model.ApplicationState
	if u.ApplicationState != nil {
		var cur string
		if err := tx.QueryRowContext(ctx,
			`SELECT application_state FROM job_offers WHERE id = ?`, id).Scan(&cur); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("read application state of offer %d: %w", id, err)
		}
		currentState = model.ApplicationState(cur)
	}

	// A location or description edit changes the text the remote detector
	// reads, so the policy is derived from the resulting values inside the
	// same transaction.
	if u.Location != nil || u.Description != nil {
		var curLoc, curRaw sql.NullString
		if err := tx.QueryRowContext(ctx,
			`SELECT location, raw_text FROM job_offers WHERE id = ?`, id).Scan(&curLoc, &curRaw); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("read offer %d for remote policy: %w", id, err)
		}
		effLoc, effDesc := curLoc.String, curRaw.String
		if u.Location != nil {
			effLoc = strings.TrimSpace(*u.Location)
		}
		if u.Description != nil {
			effDesc = strings.TrimSpace(*u.Description)
		}
		sets = append(sets, "remote_policy = ?")
		args = append(args, string(classify.DeriveRemotePolicy(effLoc, effDesc)))
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, model.FormatTime(now), id)
	res, err := tx.ExecContext(ctx,
		`UPDATE job_offers SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	if err != nil {
		return fmt.Errorf("update offer %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if u.Description != nil {
		if err := InsertSnapshotOrigin(ctx, tx, id, strings.TrimSpace(*u.Description), model.SnapshotOriginManual, now); err != nil {
			return err
		}
	}
	if u.ApplicationState != nil {
		if err := recordStateChange(ctx, tx, id, currentState, *u.ApplicationState, now, now,
			model.StateSourceManual, nil); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit offer %d update: %w", id, err)
	}
	return nil
}

// LatestSnapshot returns the most recent description snapshot of an
// offer, or ErrNotFound when none exists.
func LatestSnapshot(ctx context.Context, q Querier, offerID int64) (model.Snapshot, error) {
	var s model.Snapshot
	var origin, captured sql.NullString
	err := q.QueryRowContext(ctx,
		`SELECT id, offer_id, origin, raw_text, captured_at FROM snapshots WHERE offer_id = ? ORDER BY captured_at DESC, id DESC LIMIT 1`,
		offerID).Scan(&s.ID, &s.OfferID, &origin, &s.RawText, &captured)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Snapshot{}, ErrNotFound
	}
	if err != nil {
		return model.Snapshot{}, fmt.Errorf("latest snapshot of offer %d: %w", offerID, err)
	}
	s.Origin = model.SnapshotOrigin(origin.String)
	s.CapturedAt = parseNullTime(captured)
	return s, nil
}

// LatestSnapshots returns up to limit snapshots of an offer, newest
// first. It is used for the changed-offer diff view.
func LatestSnapshots(ctx context.Context, q Querier, offerID int64, limit int) ([]model.Snapshot, error) {
	if limit <= 0 {
		return []model.Snapshot{}, nil
	}
	rows, err := q.QueryContext(ctx,
		`SELECT id, offer_id, origin, raw_text, captured_at FROM snapshots
		 WHERE offer_id = ? ORDER BY captured_at DESC, id DESC LIMIT ?`, offerID, limit)
	if err != nil {
		return nil, fmt.Errorf("latest snapshots of offer %d: %w", offerID, err)
	}
	defer rows.Close()
	out := []model.Snapshot{}
	for rows.Next() {
		var s model.Snapshot
		var origin, captured sql.NullString
		if err := rows.Scan(&s.ID, &s.OfferID, &origin, &s.RawText, &captured); err != nil {
			return nil, fmt.Errorf("latest snapshots of offer %d: %w", offerID, err)
		}
		s.Origin = model.SnapshotOrigin(origin.String)
		s.CapturedAt = parseNullTime(captured)
		out = append(out, s)
	}
	return out, rows.Err()
}

// ProvenanceItem is a provenance row joined with its source name.
type ProvenanceItem struct {
	model.Provenance
	SourceName *string
}

// ListProvenanceDetailed returns every link an offer was seen at,
// including the source name for display.
func ListProvenanceDetailed(ctx context.Context, q Querier, offerID int64) ([]ProvenanceItem, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT p.id, p.offer_id, p.source_id, p.external_uid, p.url, p.first_seen_at, p.last_seen_at, s.name
		 FROM job_offer_provenance p
		 LEFT JOIN sources s ON s.id = p.source_id
		 WHERE p.offer_id = ? ORDER BY p.id`, offerID)
	if err != nil {
		return nil, fmt.Errorf("list provenance for offer %d: %w", offerID, err)
	}
	defer rows.Close()
	out := []ProvenanceItem{}
	for rows.Next() {
		var p ProvenanceItem
		var src sql.NullInt64
		var uid, first, last, sourceName sql.NullString
		if err := rows.Scan(&p.ID, &p.OfferID, &src, &uid, &p.URL, &first, &last, &sourceName); err != nil {
			return nil, fmt.Errorf("list provenance: %w", err)
		}
		p.SourceID = int64Ptr(src)
		p.ExternalUID = strPtr(uid)
		p.FirstSeenAt = parseNullTime(first)
		p.LastSeenAt = parseNullTime(last)
		p.SourceName = strPtr(sourceName)
		out = append(out, p)
	}
	return out, rows.Err()
}

// KnownDescriptions returns the stored non-empty descriptions of the
// offers linked to sourceID, keyed by provenance external_uid. Scanners
// pass it to adapters so a detail-page fallback can skip offers whose
// text is already stored.
func KnownDescriptions(ctx context.Context, q Querier, sourceID int64) (map[string]string, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT p.external_uid, o.raw_text
		   FROM job_offer_provenance p
		   JOIN job_offers o ON o.id = p.offer_id
		  WHERE p.source_id = ?
		    AND p.external_uid IS NOT NULL AND p.external_uid <> ''
		    AND o.raw_text IS NOT NULL AND TRIM(o.raw_text) <> ''`, sourceID)
	if err != nil {
		return nil, fmt.Errorf("known descriptions for source %d: %w", sourceID, err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var uid, text string
		if err := rows.Scan(&uid, &text); err != nil {
			return nil, fmt.Errorf("known descriptions for source %d: %w", sourceID, err)
		}
		out[uid] = text
	}
	return out, rows.Err()
}
