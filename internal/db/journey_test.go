package db

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func journeyAt(day, hour int) time.Time {
	return time.Date(2026, 11, day, hour, 0, 0, 0, time.UTC)
}

func addJourneyChange(t *testing.T, q Querier, offerID int64, from, to model.ApplicationState,
	at time.Time, source model.StateChangeSource, eventID *int64) {
	t.Helper()
	if err := recordStateChange(context.Background(), q, offerID, from, to, at, at, source, eventID); err != nil {
		t.Fatalf("record state change %s -> %s: %v", from, to, err)
	}
}

func addJourneyEvent(t *testing.T, q Querier, offerID int64, typ model.EventType, at time.Time) model.Event {
	t.Helper()
	e, err := InsertEvent(context.Background(), q, model.Event{OfferID: offerID, Type: typ, OccurredAt: at}, at)
	if err != nil {
		t.Fatalf("insert %s event: %v", typ, err)
	}
	return e
}

// TestLoadJourneyCohortSelection covers who belongs to the cohort: application
// evidence on a complete offer, hidden offers kept, everything else out.
func TestLoadJourneyCohortSelection(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := journeyAt(1, 9)
	acme, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}

	newOffer := func(title string) model.JobOffer {
		return seedMergeOffer(t, sqlDB, acme, title, "")
	}
	applied := newOffer("Applied by history")
	addJourneyChange(t, sqlDB, applied.ID, model.AppNone, model.AppApplied, journeyAt(2, 10), model.StateSourceManual, nil)

	cvSent := newOffer("Applied by event")
	addJourneyEvent(t, sqlDB, cvSent.ID, model.EventCVSent, journeyAt(2, 11))

	savedOnly := newOffer("Saved only")
	addJourneyChange(t, sqlDB, savedOnly.ID, model.AppNone, model.AppSaved, journeyAt(2, 12), model.StateSourceManual, nil)

	noneOnly := newOffer("None only")

	contactOnly := newOffer("Contact only")
	addJourneyEvent(t, sqlDB, contactOnly.ID, model.EventMessageReceived, journeyAt(2, 13))

	hidden := newOffer("Hidden application")
	addJourneyEvent(t, sqlDB, hidden.ID, model.EventInterview, journeyAt(2, 14))
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET hidden_at = ? WHERE id = ?`, model.FormatTime(journeyAt(3, 9)), hidden.ID); err != nil {
		t.Fatal(err)
	}

	incomplete, err := InsertIncompleteOffer(ctx, sqlDB, model.JobOffer{
		CompanyID:   &acme.ID,
		Title:       "Incomplete application",
		Fingerprint: "incomplete-journey",
	}, model.IncompleteMissingCompanyTitle, "{}", now)
	if err != nil {
		t.Fatal(err)
	}
	addJourneyEvent(t, sqlDB, incomplete.ID, model.EventCVSent, journeyAt(2, 15))

	cohort, err := LoadJourneyCohort(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]bool{}
	for _, c := range cohort {
		got[c.ID] = true
		if c.Company != "Acme" {
			t.Errorf("offer %d company = %q, want Acme", c.ID, c.Company)
		}
	}
	want := map[string]bool{
		"applied by history": true,
		"applied by event":   true,
		"hidden application": true,
	}
	ids := map[string]int64{
		"applied by history": applied.ID,
		"applied by event":   cvSent.ID,
		"hidden application": hidden.ID,
	}
	for label, id := range ids {
		if !got[id] {
			t.Errorf("%q (offer %d) is missing from the cohort", label, id)
		}
		delete(want, label)
	}
	if len(want) != 0 {
		t.Errorf("expected offers missing: %v", want)
	}
	for label, id := range map[string]int64{
		"saved only":     savedOnly.ID,
		"none only":      noneOnly.ID,
		"contact only":   contactOnly.ID,
		"incomplete app": incomplete.ID,
	} {
		if got[id] {
			t.Errorf("%q (offer %d) must not be in the cohort", label, id)
		}
	}
}

func TestBuildJourney(t *testing.T) {
	company := "Acme"
	cvAt := journeyAt(2, 9)
	firstInterview := journeyAt(3, 9)
	secondInterview := journeyAt(4, 9)
	rejectedAt := journeyAt(5, 9)
	backdatedAt := journeyAt(1, 9)
	backdatedApplication := time.Date(2026, 12, 1, 14, 35, 0, 0, time.UTC)
	savedAfter := time.Date(2026, 12, 1, 14, 57, 45, 0, time.UTC)

	change := func(id int64, from, to model.ApplicationState, at time.Time, source model.StateChangeSource, eventID *int64) model.StateChange {
		return model.StateChange{ID: id, OfferID: 1, From: from, To: to, OccurredAt: at, Source: source, EventID: eventID}
	}
	event := func(id int64, typ model.EventType, at time.Time) model.Event {
		return model.Event{ID: id, OfferID: 1, Type: typ, OccurredAt: at}
	}

	tests := []struct {
		name string
		rows JourneyRows
		to   time.Time
		want []string
	}{
		{
			name: "direct application enters at none",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company, Changes: []model.StateChange{
				change(1, model.AppNone, model.AppApplied, cvAt, model.StateSourceManual, nil),
			}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
			},
		},
		{
			name: "save then apply keeps both stages",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company, Changes: []model.StateChange{
				change(1, model.AppNone, model.AppSaved, journeyAt(2, 8), model.StateSourceManual, nil),
				change(2, model.AppSaved, model.AppApplied, cvAt, model.StateSourceManual, nil),
			}},
			want: []string{
				"2026-11-02T08:00|none",
				"2026-11-02T08:00|saved",
				"2026-11-02T09:00|applied",
			},
		},
		{
			name: "backdated cv_sent sorts into the past",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{event(1, model.EventCVSent, backdatedAt)},
				Changes: []model.StateChange{
					change(2, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
				}},
			want: []string{
				"2026-11-01T09:00|none",
				"2026-11-01T09:00|applied",
			},
		},
		{
			name: "a backdated application recorded after a save still ends applied",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{event(1, model.EventCVSent, backdatedApplication)},
				Changes: []model.StateChange{
					change(2, model.AppSaved, model.AppApplied, backdatedApplication, model.StateSourceEvent, eventIDPtr(1)),
					change(3, model.AppNone, model.AppSaved, savedAfter, model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-12-01T14:35|saved",
				"2026-12-01T14:35|applied",
			},
		},
		{
			name: "a journey whose first transition starts at negative enters there",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company, Changes: []model.StateChange{
				change(1, model.AppNegative, model.AppApplied, firstInterview, model.StateSourceManual, nil),
			}},
			want: []string{
				"2026-11-03T09:00|negative",
				"2026-11-03T09:00|applied",
			},
		},
		{
			name: "two interviews are two rounds",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventCVSent, cvAt),
					event(2, model.EventInterview, firstInterview),
					event(3, model.EventInterview, secondInterview),
				},
				Changes: []model.StateChange{
					change(4, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
					change(5, model.AppApplied, model.AppInterview, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
				}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
				"2026-11-03T09:00|interview|r1",
				"2026-11-04T09:00|interview|r2",
			},
		},
		{
			name: "reopening continues the round count",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventCVSent, cvAt),
					event(2, model.EventInterview, firstInterview),
					event(3, model.EventInterview, secondInterview),
					event(4, model.EventRejected, rejectedAt),
					event(5, model.EventInterview, journeyAt(6, 9)),
				},
				Changes: []model.StateChange{
					change(6, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
					change(7, model.AppApplied, model.AppInterview, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
					change(8, model.AppInterview, model.AppNegative, rejectedAt, model.StateSourceEvent, eventIDPtr(4)),
					change(9, model.AppNegative, model.AppInterview, journeyAt(6, 8), model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
				"2026-11-03T09:00|interview|r1",
				"2026-11-04T09:00|interview|r2",
				"2026-11-05T09:00|negative|rejected",
				"2026-11-06T09:00|interview|r3",
			},
		},
		{
			name: "manual interview without events is round one at a none entrance",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company, Changes: []model.StateChange{
				change(1, model.AppNone, model.AppInterview, firstInterview, model.StateSourceManual, nil),
			}},
			want: []string{
				"2026-11-03T09:00|none",
				"2026-11-03T09:00|interview|r1",
			},
		},
		{
			name: "hand-moved saved offer whose history starts at saved keeps a saved entrance",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company, Changes: []model.StateChange{
				change(1, model.AppSaved, model.AppInterview, firstInterview, model.StateSourceManual, nil),
			}},
			want: []string{
				"2026-11-03T09:00|saved",
				"2026-11-03T09:00|interview|r1",
			},
		},
		{
			name: "hand-moved saved offer with a contact is inbound",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{event(1, model.EventMessageReceived, journeyAt(2, 8))},
				Changes: []model.StateChange{
					change(2, model.AppNone, model.AppSaved, journeyAt(2, 9), model.StateSourceManual, nil),
					change(3, model.AppSaved, model.AppInterview, firstInterview, model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-02T09:00|inbound",
				"2026-11-02T09:00|saved",
				"2026-11-03T09:00|interview|r1",
			},
		},
		{
			name: "contact-first interview then rejection is inbound to negative",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, journeyAt(2, 8)),
					event(2, model.EventInterview, firstInterview),
					event(3, model.EventRejected, rejectedAt),
				},
				Changes: []model.StateChange{
					change(4, model.AppNone, model.AppInterview, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
					change(5, model.AppInterview, model.AppNegative, rejectedAt, model.StateSourceEvent, eventIDPtr(3)),
				}},
			want: []string{
				"2026-11-03T09:00|inbound",
				"2026-11-03T09:00|interview|r1",
				"2026-11-05T09:00|negative|rejected",
			},
		},
		{
			name: "contact then rejection without an interview is inbound to negative",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, journeyAt(2, 8)),
					event(2, model.EventRejected, firstInterview),
				},
				Changes: []model.StateChange{
					change(3, model.AppNone, model.AppNegative, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
				}},
			want: []string{
				"2026-11-03T09:00|inbound",
				"2026-11-03T09:00|negative|rejected",
			},
		},
		{
			name: "a contact-first journey whose history starts at saved keeps saved after inbound",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, journeyAt(2, 8)),
					event(2, model.EventInterview, firstInterview),
				},
				Changes: []model.StateChange{
					change(3, model.AppSaved, model.AppInterview, firstInterview, model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-03T09:00|inbound",
				"2026-11-03T09:00|saved",
				"2026-11-03T09:00|interview|r1",
			},
		},
		{
			name: "inbound saved offer with two event rounds",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, journeyAt(2, 8)),
					event(2, model.EventInterview, firstInterview),
					event(3, model.EventInterview, secondInterview),
				},
				Changes: []model.StateChange{
					change(4, model.AppNone, model.AppSaved, journeyAt(2, 9), model.StateSourceManual, nil),
					change(5, model.AppSaved, model.AppInterview, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
				}},
			want: []string{
				"2026-11-02T09:00|inbound",
				"2026-11-02T09:00|saved",
				"2026-11-03T09:00|interview|r1",
				"2026-11-04T09:00|interview|r2",
			},
		},
		{
			name: "inbound saved offer with a manual first round then an event round",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, journeyAt(2, 8)),
					event(2, model.EventInterview, secondInterview),
				},
				Changes: []model.StateChange{
					change(3, model.AppNone, model.AppSaved, journeyAt(2, 9), model.StateSourceManual, nil),
					change(4, model.AppSaved, model.AppInterview, firstInterview, model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-02T09:00|inbound",
				"2026-11-02T09:00|saved",
				"2026-11-04T09:00|interview|r1",
			},
		},
		{
			name: "contact-first application is inbound",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, cvAt),
					event(2, model.EventInterview, firstInterview),
				},
				Changes: []model.StateChange{
					change(3, model.AppNone, model.AppInterview, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
				}},
			want: []string{
				"2026-11-03T09:00|inbound",
				"2026-11-03T09:00|interview|r1",
			},
		},
		{
			name: "a repeated stage is one milestone",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{event(1, model.EventCVSent, cvAt)},
				Changes: []model.StateChange{
					change(2, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
					change(3, model.AppApplied, model.AppApplied, journeyAt(4, 9), model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
			},
		},
		{
			name: "contact rows between a transition and its event keep the pending round",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventMessageReceived, journeyAt(3, 10)),
					event(2, model.EventMessageSent, journeyAt(3, 11)),
					event(3, model.EventOther, journeyAt(3, 12)),
					event(4, model.EventInterview, secondInterview),
					event(5, model.EventInterview, journeyAt(5, 9)),
				},
				Changes: []model.StateChange{
					change(6, model.AppNone, model.AppApplied, cvAt, model.StateSourceManual, nil),
					change(7, model.AppApplied, model.AppInterview, firstInterview, model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
				"2026-11-04T09:00|interview|r1",
				"2026-11-05T09:00|interview|r2",
			},
		},
		{
			name: "contact rows between two rounds do not swallow the next round",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventCVSent, cvAt),
					event(2, model.EventInterview, firstInterview),
					event(3, model.EventMessageReceived, journeyAt(3, 10)),
					event(4, model.EventMessageSent, journeyAt(3, 11)),
					event(5, model.EventInterview, secondInterview),
				},
				Changes: []model.StateChange{
					change(6, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
					change(7, model.AppApplied, model.AppInterview, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
				}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
				"2026-11-03T09:00|interview|r1",
				"2026-11-04T09:00|interview|r2",
			},
		},
		{
			name: "offer and acceptance are their own stages",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventCVSent, cvAt),
					event(2, model.EventOffer, firstInterview),
				},
				Changes: []model.StateChange{
					change(3, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
					change(4, model.AppApplied, model.AppOffer, firstInterview, model.StateSourceEvent, eventIDPtr(2)),
					change(5, model.AppOffer, model.AppAccepted, secondInterview, model.StateSourceManual, nil),
				}},
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
				"2026-11-03T09:00|offer",
				"2026-11-04T09:00|accepted",
			},
		},
		{
			name: "a scheduled interview beyond the range keeps the stage entry",
			rows: JourneyRows{ID: 1, Title: "SRE", Company: company,
				Events: []model.Event{
					event(1, model.EventCVSent, cvAt),
					event(2, model.EventInterview, time.Date(2027, 1, 11, 10, 0, 0, 0, time.UTC)),
				},
				Changes: []model.StateChange{
					change(3, model.AppNone, model.AppApplied, cvAt, model.StateSourceEvent, eventIDPtr(1)),
					change(4, model.AppApplied, model.AppNegative, firstInterview, model.StateSourceMigration, nil),
					change(5, model.AppNegative, model.AppInterview, secondInterview, model.StateSourceManual, nil),
				}},
			to: time.Date(2026, 11, 10, 23, 59, 59, 0, time.UTC),
			want: []string{
				"2026-11-02T09:00|none",
				"2026-11-02T09:00|applied",
				"2026-11-03T09:00|negative|migration",
				"2026-11-04T09:00|interview|r1",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := journeyStrings(BuildJourney(tt.rows, tt.to))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("journey = %v, want %v", got, tt.want)
			}
		})
	}
}

func journeyStrings(ms []JourneyMilestone) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		s := m.At.Format("2006-01-02T15:04") + "|" + string(m.Kind)
		if m.Round > 0 {
			s += fmt.Sprintf("|r%d", m.Round)
		}
		if m.Cause != "" {
			s += "|" + m.Cause
		}
		out[i] = s
	}
	return out
}

func TestListJourneysRangeAndCutoff(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := journeyAt(1, 9)
	acme, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	started := seedMergeOffer(t, sqlDB, acme, "Started", "")
	addJourneyChange(t, sqlDB, started.ID, model.AppNone, model.AppApplied, journeyAt(5, 10), model.StateSourceManual, nil)

	old := seedMergeOffer(t, sqlDB, acme, "Old", "")
	addJourneyChange(t, sqlDB, old.ID, model.AppNone, model.AppApplied, journeyAt(2, 10), model.StateSourceManual, nil)

	scheduled := seedMergeOffer(t, sqlDB, acme, "Scheduled", "")
	addJourneyChange(t, sqlDB, scheduled.ID, model.AppNone, model.AppApplied, journeyAt(5, 10), model.StateSourceManual, nil)
	firstRound := addJourneyEvent(t, sqlDB, scheduled.ID, model.EventInterview, journeyAt(5, 11))
	addJourneyChange(t, sqlDB, scheduled.ID, model.AppApplied, model.AppInterview, journeyAt(5, 11),
		model.StateSourceEvent, &firstRound.ID)
	addJourneyEvent(t, sqlDB, scheduled.ID, model.EventInterview, journeyAt(20, 10))

	from := journeyAt(4, 0)
	to := journeyAt(10, 0)
	got, err := ListJourneys(ctx, sqlDB, &from, to)
	if err != nil {
		t.Fatal(err)
	}
	byTitle := map[string][]string{}
	for _, o := range got {
		byTitle[o.Title] = journeyStrings(o.Milestones)
	}
	if _, ok := byTitle["Old"]; ok {
		t.Error("offer applied before from must be excluded")
	}
	wantStarted := []string{
		"2026-11-05T10:00|none",
		"2026-11-05T10:00|applied",
	}
	if !reflect.DeepEqual(byTitle["Started"], wantStarted) {
		t.Errorf("Started milestones = %v, want %v", byTitle["Started"], wantStarted)
	}
	wantScheduled := []string{
		"2026-11-05T10:00|none",
		"2026-11-05T10:00|applied",
		"2026-11-05T11:00|interview|r1",
	}
	if !reflect.DeepEqual(byTitle["Scheduled"], wantScheduled) {
		t.Errorf("Scheduled milestones = %v, want %v", byTitle["Scheduled"], wantScheduled)
	}
	if len(got) != 2 {
		t.Errorf("journeys = %d, want 2", len(got))
	}

	// Without from the old application returns.
	all, err := ListJourneys(ctx, sqlDB, nil, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("unfiltered journeys = %d, want 3", len(all))
	}
}

func TestListJourneysEmptyCohort(t *testing.T) {
	sqlDB := openTest(t)
	got, err := ListJourneys(context.Background(), sqlDB, nil, journeyAt(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("journeys = %d, want 0", len(got))
	}
}

func TestListJourneysWritesNothing(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := journeyAt(1, 9)
	acme, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	o := seedMergeOffer(t, sqlDB, acme, "SRE", "")
	addJourneyChange(t, sqlDB, o.ID, model.AppNone, model.AppApplied, journeyAt(2, 9), model.StateSourceManual, nil)
	addJourneyEvent(t, sqlDB, o.ID, model.EventInterview, journeyAt(3, 9))

	tables := []string{"job_offers", "events", "state_changes", "companies", "snapshots", "notes", "job_offer_provenance"}
	before := make(map[string]int, len(tables))
	for _, table := range tables {
		before[table] = countRows(t, sqlDB, `SELECT COUNT(*) FROM `+table)
	}
	if _, err := ListJourneys(ctx, sqlDB, nil, now.Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if got := countRows(t, sqlDB, `SELECT COUNT(*) FROM `+table); got != before[table] {
			t.Errorf("%s rows = %d after read, want %d", table, got, before[table])
		}
	}
}

// TestListJourneysReflectsAnEditedInterviewDate covers the read-time promise:
// moving the event moves the round on the next read, and the read itself does
// not invent history.
func TestListJourneysReflectsAnEditedInterviewDate(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := journeyAt(1, 9)
	acme, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	o := seedMergeOffer(t, sqlDB, acme, "SRE", "")
	addJourneyEvent(t, sqlDB, o.ID, model.EventCVSent, journeyAt(2, 9))
	interview := addJourneyEvent(t, sqlDB, o.ID, model.EventInterview, journeyAt(5, 9))

	round := func(t *testing.T) JourneyMilestone {
		t.Helper()
		offers, err := ListJourneys(ctx, sqlDB, nil, journeyAt(20, 9))
		if err != nil {
			t.Fatal(err)
		}
		if len(offers) != 1 {
			t.Fatalf("journeys = %d, want 1", len(offers))
		}
		for _, m := range offers[0].Milestones {
			if m.Kind == MilestoneInterview {
				return m
			}
		}
		t.Fatal("journey has no interview milestone")
		return JourneyMilestone{}
	}

	before := round(t)
	if !before.At.Equal(journeyAt(5, 9)) || before.Round != 1 {
		t.Fatalf("initial round = %+v, want 2026-11-05 09:00 round 1", before)
	}

	movedTo := journeyAt(10, 14)
	if err := UpdateEvent(ctx, sqlDB, interview.ID, EventUpdate{OccurredAt: &movedTo}); err != nil {
		t.Fatal(err)
	}
	after := round(t)
	if !after.At.Equal(movedTo) || after.Round != 1 {
		t.Errorf("round after edit = %+v, want %v round 1", after, movedTo)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM state_changes`); n != 0 {
		t.Errorf("state_changes rows = %d after read, want 0", n)
	}
}

func eventIDPtr(id int64) *int64 { return &id }
