package db

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

// JourneyMilestoneKind identifies one node of an application journey. It
// mirrors the application states plus the derived inbound entrance.
type JourneyMilestoneKind string

const (
	MilestoneNone       JourneyMilestoneKind = "none"
	MilestoneSaved      JourneyMilestoneKind = "saved"
	MilestoneApplied    JourneyMilestoneKind = "applied"
	MilestoneInterview  JourneyMilestoneKind = "interview"
	MilestoneOffer      JourneyMilestoneKind = "offer"
	MilestoneAccepted   JourneyMilestoneKind = "accepted"
	MilestoneTurnedDown JourneyMilestoneKind = "turned_down"
	MilestoneNegative   JourneyMilestoneKind = "negative"
	// MilestoneInbound is the entrance of a contact-first application: the
	// recruiter came to the user and no applied stage was ever recorded.
	MilestoneInbound JourneyMilestoneKind = "inbound"
)

// journeyStageKinds are the state milestones a journey can hold.
var journeyStageKinds = map[model.ApplicationState]JourneyMilestoneKind{
	model.AppNone:       MilestoneNone,
	model.AppSaved:      MilestoneSaved,
	model.AppApplied:    MilestoneApplied,
	model.AppInterview:  MilestoneInterview,
	model.AppOffer:      MilestoneOffer,
	model.AppAccepted:   MilestoneAccepted,
	model.AppTurnedDown: MilestoneTurnedDown,
	model.AppNegative:   MilestoneNegative,
}

// applicationEvidenceStates are the state_changes targets that prove an
// offer was applied to; applicationEvidenceEvents are the event types that
// prove the same thing.
var applicationEvidenceStates = []model.ApplicationState{
	model.AppApplied, model.AppInterview, model.AppOffer,
	model.AppAccepted, model.AppTurnedDown, model.AppNegative,
}

var applicationEvidenceEvents = []model.EventType{
	model.EventCVSent, model.EventInterview, model.EventOffer,
	model.EventRejected, model.EventGhosted,
}

// JourneyMilestone is one entry of an offer's reconstructed journey. At is
// the effective time of the row that produced it; Round is set for
// interview milestones only and Cause for negative ones (rejected,
// ghosted, manual, scan, merge or migration).
type JourneyMilestone struct {
	At    time.Time
	Kind  JourneyMilestoneKind
	Round int
	Cause string
}

// JourneyOffer is one cohort member with its reconstructed journey.
type JourneyOffer struct {
	ID         int64
	Title      string
	Company    string
	Milestones []JourneyMilestone
}

// JourneyRows is the raw input of the projection: one cohort offer and the
// rows that describe its lifecycle.
type JourneyRows struct {
	ID      int64
	Title   string
	Company string
	Events  []model.Event
	Changes []model.StateChange
}

// LoadJourneyCohort returns the complete offers with application evidence,
// each with its events and state_changes rows. Incomplete offers are
// excluded; hidden offers are kept. Nothing is written.
func LoadJourneyCohort(ctx context.Context, q Querier) ([]JourneyRows, error) {
	statePlaceholders := make([]string, len(applicationEvidenceStates))
	for i := range applicationEvidenceStates {
		statePlaceholders[i] = "?"
	}
	eventPlaceholders := make([]string, len(applicationEvidenceEvents))
	for i := range applicationEvidenceEvents {
		eventPlaceholders[i] = "?"
	}
	args := make([]any, 0, len(applicationEvidenceStates)+len(applicationEvidenceEvents))
	for _, s := range applicationEvidenceStates {
		args = append(args, string(s))
	}
	for _, e := range applicationEvidenceEvents {
		args = append(args, string(e))
	}

	rows, err := q.QueryContext(ctx,
		`SELECT o.id, o.title, COALESCE(c.name, '')
		 FROM job_offers o LEFT JOIN companies c ON c.id = o.company_id
		 WHERE o.incomplete_reason IS NULL
		   AND (EXISTS (SELECT 1 FROM state_changes sc WHERE sc.offer_id = o.id
		                AND sc.to_state IN (`+strings.Join(statePlaceholders, ", ")+`))
		        OR EXISTS (SELECT 1 FROM events e WHERE e.offer_id = o.id
		                   AND e.type IN (`+strings.Join(eventPlaceholders, ", ")+`)))
		 ORDER BY o.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("list journey cohort: %w", err)
	}
	out := []JourneyRows{}
	index := map[int64]int{}
	for rows.Next() {
		var r JourneyRows
		if err := rows.Scan(&r.ID, &r.Title, &r.Company); err != nil {
			rows.Close()
			return nil, fmt.Errorf("list journey cohort: %w", err)
		}
		index[r.ID] = len(out)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("list journey cohort: %w", err)
	}
	rows.Close()
	if len(out) == 0 {
		return out, nil
	}

	in := make([]string, len(out))
	idArgs := make([]any, len(out))
	for i, r := range out {
		in[i] = "?"
		idArgs[i] = r.ID
	}
	if err := loadJourneyEvents(ctx, q, strings.Join(in, ", "), idArgs, out, index); err != nil {
		return nil, err
	}
	if err := loadJourneyChanges(ctx, q, strings.Join(in, ", "), idArgs, out, index); err != nil {
		return nil, err
	}
	return out, nil
}

func loadJourneyEvents(ctx context.Context, q Querier, in string, args []any, out []JourneyRows, index map[int64]int) error {
	rows, err := q.QueryContext(ctx,
		`SELECT id, offer_id, type, description, occurred_at, created_at
		 FROM events WHERE offer_id IN (`+in+`) ORDER BY offer_id, occurred_at, id`, args...)
	if err != nil {
		return fmt.Errorf("list journey events: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var e model.Event
		var typ, occurred, created string
		var description *string
		if err := rows.Scan(&e.ID, &e.OfferID, &typ, &description, &occurred, &created); err != nil {
			return fmt.Errorf("list journey events: %w", err)
		}
		e.Type = model.EventType(typ)
		e.Description = description
		e.OccurredAt = parseTime(occurred)
		e.CreatedAt = parseTime(created)
		if i, ok := index[e.OfferID]; ok {
			out[i].Events = append(out[i].Events, e)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list journey events: %w", err)
	}
	return nil
}

func loadJourneyChanges(ctx context.Context, q Querier, in string, args []any, out []JourneyRows, index map[int64]int) error {
	rows, err := q.QueryContext(ctx,
		`SELECT id, offer_id, from_state, to_state, occurred_at, recorded_at, source, event_id
		 FROM state_changes WHERE offer_id IN (`+in+`) ORDER BY offer_id, occurred_at, id`, args...)
	if err != nil {
		return fmt.Errorf("list journey state changes: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var c model.StateChange
		var from, to, occurred, recorded, source string
		var eventID sql.NullInt64
		if err := rows.Scan(&c.ID, &c.OfferID, &from, &to, &occurred, &recorded, &source, &eventID); err != nil {
			return fmt.Errorf("list journey state changes: %w", err)
		}
		c.From = model.ApplicationState(from)
		c.To = model.ApplicationState(to)
		c.OccurredAt = parseTime(occurred)
		c.RecordedAt = parseTime(recorded)
		c.Source = model.StateChangeSource(source)
		c.EventID = int64Ptr(eventID)
		if i, ok := index[c.OfferID]; ok {
			out[i].Changes = append(out[i].Changes, c)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list journey state changes: %w", err)
	}
	return nil
}

// journeyRow is one events or state_changes row in effective-time order.
// Equal timestamps sort by row id across both tables.
type journeyRow struct {
	at     time.Time
	id     int64
	event  *model.Event
	change *model.StateChange
}

// BuildJourney reconstructs an offer's milestone sequence: stage entries
// from state_changes, rounds from interview events, and an entrance from the
// journey's recorded origin. Rows are visited in occurred_at order, but the
// state chain decides which transitions connect: a transition is accepted
// only when it starts at the stage the journey currently holds. This keeps a
// backdated cv_sent (whose effective time precedes the save that recorded it)
// from ending the journey on the stage it actually left.
//
// to is the range end. An interview event scheduled after it must not move
// the stage entry out of the range: the application is in the interview
// stage by the cutoff, the round itself happens later. A zero to disables
// the guard.
func BuildJourney(rows JourneyRows, to time.Time) []JourneyMilestone {
	merged := make([]journeyRow, 0, len(rows.Events)+len(rows.Changes))
	for i := range rows.Events {
		merged = append(merged, journeyRow{at: rows.Events[i].OccurredAt, id: rows.Events[i].ID, event: &rows.Events[i]})
	}
	for i := range rows.Changes {
		merged = append(merged, journeyRow{at: rows.Changes[i].OccurredAt, id: rows.Changes[i].ID, change: &rows.Changes[i]})
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if !merged[i].at.Equal(merged[j].at) {
			return merged[i].at.Before(merged[j].at)
		}
		return merged[i].id < merged[j].id
	})

	eventByID := make(map[int64]model.Event, len(rows.Events))
	for _, e := range rows.Events {
		eventByID[e.ID] = e
	}

	origin := earliestFrom(rows.Changes)
	current := origin

	out := make([]JourneyMilestone, 0, len(merged)+1)
	nextRound := 1
	// pending indexes an interview milestone written by a transition and not
	// yet backed by an interview event. A following event in the same
	// episode reuses its round and date instead of adding a duplicate.
	pending := -1
	for i := range merged {
		row := &merged[i]
		if row.change != nil {
			c := row.change
			// The chain decides the order; the clock only times the step. A
			// row that cannot connect is out of effective order and is
			// skipped, never merged into the latest stage.
			if c.From != current {
				continue
			}
			kind, ok := journeyStageKinds[c.To]
			if !ok {
				continue
			}
			if c.To == model.AppInterview {
				// A transition into the interview stage is round k only when
				// no interview event defines that episode; otherwise the
				// event supplies the round.
				if !(len(out) > 0 && out[len(out)-1].Kind == MilestoneInterview) {
					out = append(out, JourneyMilestone{At: c.OccurredAt, Kind: MilestoneInterview, Round: nextRound})
					nextRound++
					pending = len(out) - 1
				}
				current = model.AppInterview
				continue
			}
			pending = -1
			out = appendJourneyMilestone(out, JourneyMilestone{
				At:    c.OccurredAt,
				Kind:  kind,
				Cause: changeCause(c, eventByID),
			})
			current = c.To
			continue
		}

		e := row.event
		switch e.Type {
		case model.EventCVSent:
			out = appendJourneyMilestone(out, JourneyMilestone{At: e.OccurredAt, Kind: MilestoneApplied})
			current = model.AppApplied
		case model.EventInterview:
			if pending >= 0 {
				if to.IsZero() || !e.OccurredAt.After(to) {
					out[pending].At = e.OccurredAt
				}
				pending = -1
			} else {
				out = append(out, JourneyMilestone{At: e.OccurredAt, Kind: MilestoneInterview, Round: nextRound})
				nextRound++
			}
			current = model.AppInterview
		case model.EventOffer:
			out = appendJourneyMilestone(out, JourneyMilestone{At: e.OccurredAt, Kind: MilestoneOffer})
			current = model.AppOffer
		case model.EventRejected:
			out = appendJourneyMilestone(out, JourneyMilestone{At: e.OccurredAt, Kind: MilestoneNegative, Cause: string(e.Type)})
			current = model.AppNegative
		case model.EventGhosted:
			out = appendJourneyMilestone(out, JourneyMilestone{At: e.OccurredAt, Kind: MilestoneNegative, Cause: string(e.Type)})
			current = model.AppNegative
		}
	}
	if len(out) == 0 {
		return out
	}
	return addEntrance(out, origin, rows.Events)
}

// addEntrance prefixes the journey's entry milestone. A contact-first
// application (no applied stage and a message_received event before the
// first application milestone) enters at Inbound; every other journey
// begins at the origin state of its earliest recorded transition. Requiring
// the contact event keeps a hand-moved saved offer from being labelled
// inbound.
func addEntrance(ms []JourneyMilestone, origin model.ApplicationState, events []model.Event) []JourneyMilestone {
	hasApplied := false
	for _, m := range ms {
		if m.Kind == MilestoneApplied {
			hasApplied = true
			break
		}
	}
	first := ms[0]
	entrance, ok := journeyStageKinds[origin]
	if !ok {
		entrance = MilestoneNone
	}
	journey := ms
	if first.Kind != entrance {
		journey = append([]JourneyMilestone{{At: first.At, Kind: entrance}}, ms...)
	}
	if firstApp := firstApplicationMilestone(ms); !hasApplied && firstApp != nil &&
		contactBefore(events, firstApp.At) {
		// Inbound replaces the synthetic None entrance; a real recorded
		// origin (for example a history that starts at Saved) stays visible
		// after it.
		rest := journey
		if rest[0].Kind == MilestoneNone {
			rest = rest[1:]
		}
		return append([]JourneyMilestone{{At: first.At, Kind: MilestoneInbound}}, rest...)
	}
	return journey
}

// contactBefore reports whether a recruiter contact event precedes at.
func contactBefore(events []model.Event, at time.Time) bool {
	for _, e := range events {
		if e.Type == model.EventMessageReceived && e.OccurredAt.Before(at) {
			return true
		}
	}
	return false
}

// earliestFrom returns the source state of the earliest state change. An
// unknown source or no history means the journey entered at None.
func earliestFrom(changes []model.StateChange) model.ApplicationState {
	var earliest *model.StateChange
	for i := range changes {
		c := &changes[i]
		if earliest == nil || c.OccurredAt.Before(earliest.OccurredAt) ||
			(c.OccurredAt.Equal(earliest.OccurredAt) && c.ID < earliest.ID) {
			earliest = c
		}
	}
	if earliest == nil {
		return model.AppNone
	}
	return earliest.From
}

// appendJourneyMilestone appends m unless it repeats the immediately
// preceding stage (same kind and, for a round, the same round).
func appendJourneyMilestone(out []JourneyMilestone, m JourneyMilestone) []JourneyMilestone {
	if len(out) > 0 {
		last := out[len(out)-1]
		if last.Kind == m.Kind && last.Round == m.Round {
			return out
		}
	}
	return append(out, m)
}

// changeCause labels a negative transition for tooltips. A transition
// linked to a rejected or ghosted event carries the event type; otherwise
// it carries the source that wrote the row.
func changeCause(c *model.StateChange, events map[int64]model.Event) string {
	if c.To != model.AppNegative {
		return ""
	}
	if c.EventID != nil {
		if e, ok := events[*c.EventID]; ok {
			switch e.Type {
			case model.EventRejected, model.EventGhosted:
				return string(e.Type)
			}
		}
	}
	return string(c.Source)
}

// firstApplicationMilestone returns the first milestone that means the user
// applied, skipping the entrance and any save. It is nil when the journey
// holds no application.
func firstApplicationMilestone(ms []JourneyMilestone) *JourneyMilestone {
	for i := range ms {
		switch ms[i].Kind {
		case MilestoneApplied, MilestoneInterview, MilestoneOffer, MilestoneAccepted,
			MilestoneTurnedDown, MilestoneNegative:
			return &ms[i]
		}
	}
	return nil
}

// ListJourneys reconstructs the cohort's journeys. from, when non-nil,
// keeps only offers whose first application milestone is on or after it;
// to caps the drawn milestones. Both bounds compare against the stored UTC
// effective times. Nothing is written.
func ListJourneys(ctx context.Context, q Querier, from *time.Time, to time.Time) ([]JourneyOffer, error) {
	cohort, err := LoadJourneyCohort(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]JourneyOffer, 0, len(cohort))
	for _, rows := range cohort {
		ms := BuildJourney(rows, to)
		if len(ms) == 0 {
			continue
		}
		if from != nil {
			first := firstApplicationMilestone(ms)
			if first == nil || first.At.Before(*from) {
				continue
			}
		}
		if !to.IsZero() {
			cut := make([]JourneyMilestone, 0, len(ms))
			for _, m := range ms {
				if !m.At.After(to) {
					cut = append(cut, m)
				}
			}
			ms = cut
		}
		if len(ms) == 0 {
			continue
		}
		out = append(out, JourneyOffer{
			ID:         rows.ID,
			Title:      rows.Title,
			Company:    rows.Company,
			Milestones: ms,
		})
	}
	return out, nil
}
