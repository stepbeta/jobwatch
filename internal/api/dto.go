package api

import (
	"encoding/json"
	"time"

	"github.com/stepbeta/jobwatch/internal/classify"
	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/places"
)

type sourceJSON struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	URL             string          `json:"url"`
	SourceType      string          `json:"source_type"`
	Config          json.RawMessage `json:"config"`
	ResolvedCompany string          `json:"resolved_company"`
	Enabled         bool            `json:"enabled"`
	LastScanAt      *string         `json:"last_scan_at"`
	LastScanStatus  *string         `json:"last_scan_status"`
	CreatedAt       *string         `json:"created_at"`
}

func sourceToJSON(s model.Source) sourceJSON {
	cfg := json.RawMessage(s.ConfigJSON)
	if len(cfg) == 0 || !json.Valid(cfg) {
		cfg = json.RawMessage("{}")
	}
	out := sourceJSON{
		ID:         s.ID,
		Name:       s.Name,
		URL:        s.URL,
		SourceType: string(s.Type),
		Config:     cfg,
		Enabled:    s.Enabled,
		CreatedAt:  timeString(s.CreatedAt),
	}
	if s.LastScanAt != nil {
		out.LastScanAt = timeString(*s.LastScanAt)
	}
	if s.LastScanStatus != nil {
		st := string(*s.LastScanStatus)
		out.LastScanStatus = &st
	}
	return out
}

type companyJSON struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	NameNormalized string  `json:"name_normalized"`
	Website        *string `json:"website"`
	CreatedAt      *string `json:"created_at"`
	OfferCount     int     `json:"offer_count"`
	NoteCount      int     `json:"note_count"`
}

func companyToJSON(c model.Company) companyJSON {
	return companyJSON{
		ID:             c.ID,
		Name:           c.Name,
		NameNormalized: c.NameNormalized,
		Website:        c.Website,
		CreatedAt:      timeString(c.CreatedAt),
	}
}

func companyItemToJSON(c db.CompanyListItem) companyJSON {
	out := companyToJSON(c.Company)
	out.OfferCount = c.OfferCount
	out.NoteCount = c.NoteCount
	return out
}

type companyCandidateJSON struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	NameNormalized string `json:"name_normalized"`
	Score          int    `json:"score"`
	Reason         string `json:"reason"`
}

// matchReasonJSON is one profile term that contributed to an affinity.
type matchReasonJSON struct {
	Term   string `json:"term"`
	Weight int    `json:"weight"`
	Bucket string `json:"bucket"`
}

// matchReasonsJSON is the read-time explanation of both affinities. The
// location side carries the winning alternative and the per-alternative
// evidence; it is not a flat term list.
type matchReasonsJSON struct {
	Title    []matchReasonJSON   `json:"title"`
	Location locationReasonsJSON `json:"location"`
}

type locationWinnerJSON struct {
	Alternative string `json:"alternative"`
	Place       string `json:"place"`
	Value       int    `json:"value"`
	Policy      string `json:"policy"`
}

type locationAlternativeJSON struct {
	Alternative string `json:"alternative"`
	Place       string `json:"place"`
	Value       int    `json:"value"`
	Policy      string `json:"policy"`
}

type locationReasonsJSON struct {
	Score        int                       `json:"score"`
	Winner       *locationWinnerJSON       `json:"winner"`
	Alternatives []locationAlternativeJSON `json:"alternatives"`
	Unmapped     []string                  `json:"unmapped"`
	Source       string                    `json:"source"`
}

// stalenessJSON is the computed age of the current application stage.
type stalenessJSON struct {
	Level string `json:"level"`
	Days  int    `json:"days"`
	Clock string `json:"clock"`
}

func stalenessToJSON(s model.Staleness) stalenessJSON {
	return stalenessJSON{Level: string(s.Level), Days: s.Days, Clock: string(s.Clock)}
}

type offerJSON struct {
	ID                   int64            `json:"id"`
	CompanyID            *int64           `json:"company_id"`
	CompanyName          string           `json:"company_name"`
	Title                string           `json:"title"`
	Location             *string          `json:"location"`
	RemotePolicy         string           `json:"remote_policy"`
	RemotePolicyAccepted bool             `json:"remote_policy_accepted"`
	TitleAffinity        int              `json:"title_affinity"`
	LocationAffinity     int              `json:"location_affinity"`
	MatchReasons         matchReasonsJSON `json:"match_reasons"`
	URL                  *string          `json:"url"`
	OfferState           string           `json:"offer_state"`
	ApplicationState     string           `json:"application_state"`
	FirstSeenAt          string           `json:"first_seen_at"`
	LastSeenAt           string           `json:"last_seen_at"`
	UpdatedAt            string           `json:"updated_at"`
	LastEventAt          *string          `json:"last_event_at"`
	InterviewCount       *int             `json:"interview_count,omitempty"`
	InterviewDates       []string         `json:"interview_dates,omitempty"`
	SavedAt              *string          `json:"saved_at"`
	HiddenAt             *string          `json:"hidden_at"`
	Staleness            stalenessJSON    `json:"staleness"`
	RawText              *string          `json:"raw_text,omitempty"`
	IncompleteReason     string           `json:"incomplete_reason,omitempty"`
	IncompleteRaw        json.RawMessage  `json:"incomplete_raw,omitempty"`
}

func offerToJSON(o db.OfferListItem, p model.SearchProfile, vocab *places.Vocabulary) offerJSON {
	out := offerModelToJSON(o.JobOffer, o.CompanyName, p, vocab)
	if o.LastEventAt != nil {
		out.LastEventAt = timeString(*o.LastEventAt)
	}
	// A listing always carries the count, including zero, so the client
	// has no separate unknown state. Detail payloads leave it nil.
	count := o.InterviewCount
	out.InterviewCount = &count
	if len(o.InterviewDates) > 0 {
		dates := make([]string, len(o.InterviewDates))
		for i, at := range o.InterviewDates {
			dates[i] = model.FormatTime(at)
		}
		out.InterviewDates = dates
	}
	return out
}

// offerModelToJSON serializes an offer and computes its title and
// location affinity from the given profile. Scores are never read from
// the (deprecated) stored columns.
func offerModelToJSON(o model.JobOffer, companyName string, p model.SearchProfile, vocab *places.Vocabulary) offerJSON {
	res := classify.Score(o.Title, derefString(o.Location), derefString(o.RawText), p, vocab)
	return offerJSON{
		ID:                   o.ID,
		CompanyID:            o.CompanyID,
		CompanyName:          companyName,
		Title:                o.Title,
		Location:             o.Location,
		RemotePolicy:         string(o.RemotePolicy),
		RemotePolicyAccepted: p.Accepts(o.RemotePolicy),
		TitleAffinity:        res.TitleAffinity.Score,
		LocationAffinity:     res.LocationAffinity.Score,
		MatchReasons:         matchReasonsToJSON(res),
		URL:                  o.URL,
		OfferState:           string(o.OfferState),
		ApplicationState:     string(o.ApplicationState),
		FirstSeenAt:          model.FormatTime(o.FirstSeenAt),
		LastSeenAt:           model.FormatTime(o.LastSeenAt),
		UpdatedAt:            model.FormatTime(o.UpdatedAt),
		SavedAt:              timeStringPtr(o.SavedAt),
		HiddenAt:             timeStringPtr(o.HiddenAt),
		IncompleteReason:     string(o.IncompleteReason),
		IncompleteRaw:        rawJSON(o.IncompleteRaw),
	}
}

// matchReasonsToJSON converts the structured classifier reasons.
func matchReasonsToJSON(res classify.Result) matchReasonsJSON {
	title := make([]matchReasonJSON, 0, len(res.TitleAffinity.Matches))
	for _, m := range res.TitleAffinity.Matches {
		title = append(title, matchReasonJSON{Term: m.Term, Weight: m.Weight, Bucket: string(m.Bucket)})
	}
	loc := res.LocationAffinity
	out := locationReasonsJSON{
		Score:        loc.Score,
		Alternatives: make([]locationAlternativeJSON, 0, len(loc.Alternatives)),
		Unmapped:     append([]string{}, loc.Unmapped...),
		Source:       loc.Source,
	}
	if loc.Winner != nil {
		out.Winner = &locationWinnerJSON{
			Alternative: loc.Winner.Alternative,
			Place:       loc.Winner.Place,
			Value:       loc.Winner.Value,
			Policy:      string(loc.Winner.Policy),
		}
	}
	for _, a := range loc.Alternatives {
		out.Alternatives = append(out.Alternatives, locationAlternativeJSON{
			Alternative: a.Alternative,
			Place:       a.Place,
			Value:       a.Value,
			Policy:      string(a.Policy),
		})
	}
	return matchReasonsJSON{Title: title, Location: out}
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// timeStringPtr formats a nullable time, returning nil for nil or zero.
func timeStringPtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := model.FormatTime(*t)
	return &s
}

// rawJSON returns valid stored JSON or null.
func rawJSON(s *string) json.RawMessage {
	if s == nil || !json.Valid([]byte(*s)) {
		return nil
	}
	return json.RawMessage(*s)
}

type provenanceJSON struct {
	ID          int64   `json:"id"`
	SourceID    *int64  `json:"source_id"`
	SourceName  *string `json:"source_name"`
	ExternalUID *string `json:"external_uid"`
	URL         string  `json:"url"`
	FirstSeenAt *string `json:"first_seen_at"`
	LastSeenAt  *string `json:"last_seen_at"`
}

func provenanceToJSON(p db.ProvenanceItem) provenanceJSON {
	return provenanceJSON{
		ID:          p.ID,
		SourceID:    p.SourceID,
		SourceName:  p.SourceName,
		ExternalUID: p.ExternalUID,
		URL:         p.URL,
		FirstSeenAt: timeString(p.FirstSeenAt),
		LastSeenAt:  timeString(p.LastSeenAt),
	}
}

type offerDuplicateJSON struct {
	ID               int64    `json:"id"`
	Title            string   `json:"title"`
	Location         *string  `json:"location"`
	URL              *string  `json:"url"`
	OfferState       string   `json:"offer_state"`
	ApplicationState string   `json:"application_state"`
	LastSeenAt       string   `json:"last_seen_at"`
	Sources          []string `json:"sources"`
}

func offerDuplicateToJSON(d db.OfferDuplicate) offerDuplicateJSON {
	sources := d.Sources
	if sources == nil {
		sources = []string{}
	}
	return offerDuplicateJSON{
		ID:               d.ID,
		Title:            d.Title,
		Location:         d.Location,
		URL:              d.URL,
		OfferState:       string(d.OfferState),
		ApplicationState: string(d.ApplicationState),
		LastSeenAt:       model.FormatTime(d.LastSeenAt),
		Sources:          sources,
	}
}

type eventJSON struct {
	ID          int64   `json:"id"`
	OfferID     int64   `json:"offer_id"`
	Type        string  `json:"type"`
	Description *string `json:"description"`
	OccurredAt  string  `json:"occurred_at"`
	CreatedAt   *string `json:"created_at"`
}

func eventToJSON(e model.Event) eventJSON {
	return eventJSON{
		ID:          e.ID,
		OfferID:     e.OfferID,
		Type:        string(e.Type),
		Description: e.Description,
		OccurredAt:  model.FormatTime(e.OccurredAt),
		CreatedAt:   timeString(e.CreatedAt),
	}
}

type stateChangeJSON struct {
	ID              int64  `json:"id"`
	OfferID         int64  `json:"offer_id"`
	FromState       string `json:"from_state"`
	ToState         string `json:"to_state"`
	OccurredAt      string `json:"occurred_at"`
	RecordedAt      string `json:"recorded_at"`
	Source          string `json:"source"`
	EventID         *int64 `json:"event_id"`
	DurationSeconds *int64 `json:"duration_seconds"`
}

// stateChangesToJSON serializes history in effective-time order and adds the
// duration since the previous entry. The first entry has no predecessor.
func stateChangesToJSON(changes []model.StateChange) []stateChangeJSON {
	out := make([]stateChangeJSON, 0, len(changes))
	var previous time.Time
	for i, c := range changes {
		item := stateChangeJSON{
			ID:         c.ID,
			OfferID:    c.OfferID,
			FromState:  string(c.From),
			ToState:    string(c.To),
			OccurredAt: model.FormatTime(c.OccurredAt),
			RecordedAt: model.FormatTime(c.RecordedAt),
			Source:     string(c.Source),
			EventID:    c.EventID,
		}
		if i > 0 {
			seconds := int64(c.OccurredAt.Sub(previous) / time.Second)
			item.DurationSeconds = &seconds
		}
		out = append(out, item)
		previous = c.OccurredAt
	}
	return out
}

type noteJSON struct {
	ID            int64   `json:"id"`
	EntityType    string  `json:"entity_type"`
	EntityID      int64   `json:"entity_id"`
	Body          string  `json:"body"`
	PinnedEventID *int64  `json:"pinned_event_id"`
	CreatedAt     *string `json:"created_at"`
	UpdatedAt     *string `json:"updated_at"`
}

func noteToJSON(n model.Note) noteJSON {
	return noteJSON{
		ID:            n.ID,
		EntityType:    string(n.EntityType),
		EntityID:      n.EntityID,
		Body:          n.Body,
		PinnedEventID: n.PinnedEventID,
		CreatedAt:     timeString(n.CreatedAt),
		UpdatedAt:     timeString(n.UpdatedAt),
	}
}

type interviewEntryJSON struct {
	ID           int64   `json:"id"`
	Question     string  `json:"question"`
	Answer       string  `json:"answer"`
	AnswerFormat string  `json:"answer_format"`
	Category     *string `json:"category"`
	DisplayOrder *int    `json:"display_order"`
	CreatedAt    *string `json:"created_at"`
	UpdatedAt    *string `json:"updated_at"`
}

func interviewEntryToJSON(e model.InterviewEntry) interviewEntryJSON {
	return interviewEntryJSON{
		ID:           e.ID,
		Question:     e.Question,
		Answer:       e.Answer,
		AnswerFormat: string(e.AnswerFormat),
		Category:     e.Category,
		DisplayOrder: e.DisplayOrder,
		CreatedAt:    timeString(e.CreatedAt),
		UpdatedAt:    timeString(e.UpdatedAt),
	}
}

type snapshotJSON struct {
	ID         int64  `json:"id"`
	Origin     string `json:"origin"`
	RawText    string `json:"raw_text"`
	CapturedAt string `json:"captured_at"`
}

func snapshotToJSON(s model.Snapshot) snapshotJSON {
	return snapshotJSON{
		ID:         s.ID,
		Origin:     string(s.Origin),
		RawText:    s.RawText,
		CapturedAt: model.FormatTime(s.CapturedAt),
	}
}

type snapshotSummaryJSON struct {
	ID         int64   `json:"id"`
	Origin     string  `json:"origin"`
	CapturedAt string  `json:"captured_at"`
	TextLength int     `json:"text_length"`
	RawText    *string `json:"raw_text,omitempty"`
}

func snapshotInfoToJSON(s db.SnapshotInfo) snapshotSummaryJSON {
	return snapshotSummaryJSON{
		ID:         s.ID,
		Origin:     string(s.Origin),
		CapturedAt: model.FormatTime(s.CapturedAt),
		TextLength: s.TextLength,
		RawText:    s.RawText,
	}
}

type snapshotRefJSON struct {
	ID         int64  `json:"id"`
	CapturedAt string `json:"captured_at"`
}

type diffLineJSON struct {
	Op   string `json:"op"`
	Text string `json:"text"`
}

type snapshotDiffJSON struct {
	From  snapshotRefJSON `json:"from"`
	To    snapshotRefJSON `json:"to"`
	Lines []diffLineJSON  `json:"lines"`
}
