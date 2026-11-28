package scan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/sources"
)

// fakeFetcher returns, per source ID, the configured offers or error.
// It records the known-description map the scanner passed in.
type fakeFetcher struct {
	offers map[int64][]sources.RawOffer
	errs   map[int64]error
	known  map[int64]map[string]string
}

func (f *fakeFetcher) Fetch(ctx context.Context, src model.Source) ([]sources.RawOffer, error) {
	if f.known == nil {
		f.known = map[int64]map[string]string{}
	}
	f.known[src.ID] = sources.KnownDescriptions(ctx)
	if err := f.errs[src.ID]; err != nil {
		return nil, err
	}
	return f.offers[src.ID], nil
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }
func (c *clock) advance()       { c.t = c.t.Add(time.Hour) }

func setup(t *testing.T) (*sql.DB, *Scanner, *fakeFetcher, *clock) {
	t.Helper()
	sqlDB, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "scan.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	// Isolate each test from the sources seeded by migrations 0002/0003.
	if _, err := sqlDB.ExecContext(context.Background(), `DELETE FROM sources`); err != nil {
		t.Fatalf("clear sources: %v", err)
	}
	ff := &fakeFetcher{offers: map[int64][]sources.RawOffer{}, errs: map[int64]error{}}
	c := &clock{t: time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC)}
	return sqlDB, &Scanner{DB: sqlDB, Fetcher: ff, Now: c.now}, ff, c
}

func addSource(t *testing.T, sqlDB *sql.DB, name, cfg string) model.Source {
	t.Helper()
	src, err := db.InsertSource(context.Background(), sqlDB, model.Source{
		Name: name, URL: "https://example.com/" + name, Type: model.SourceGreenhouse, ConfigJSON: cfg, Enabled: true,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func offerByTitle(t *testing.T, sqlDB *sql.DB, title string) model.JobOffer {
	t.Helper()
	var id int64
	if err := sqlDB.QueryRow(`SELECT id FROM job_offers WHERE title = ?`, title).Scan(&id); err != nil {
		t.Fatalf("offer %q: %v", title, err)
	}
	o, err := db.GetOffer(context.Background(), sqlDB, id)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func count(t *testing.T, sqlDB *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := sqlDB.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

var (
	rawSRE = sources.RawOffer{ExternalUID: "1", Title: "Site Reliability Engineer", Location: "Paris, France",
		URL: "https://ex.com/jobs/1", Description: "Run Kubernetes."}
	rawSREChanged = sources.RawOffer{ExternalUID: "1", Title: "Site Reliability Engineer", Location: "Paris, France",
		URL: "https://ex.com/jobs/1", Description: "Run Kubernetes and Terraform."}
	rawPlatform = sources.RawOffer{ExternalUID: "2", Title: "Platform Engineer (H/F)", Location: "Remote - France",
		URL: "https://ex.com/jobs/2", Description: "Build the platform."}
	// rawKeep keeps a source populated when the test needs the other offers
	// to disappear without tripping the empty-observation guard.
	rawKeep = sources.RawOffer{ExternalUID: "keep", Title: "Keepalive Role", Location: "Paris",
		URL: "https://ex.com/jobs/keep", Description: "Stays listed."}
)

func TestScanLifecycle(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme SAS"}`)
	ctx := context.Background()

	type wantOffer struct {
		title     string
		state     model.OfferState
		snapshots int
	}
	steps := []struct {
		name       string
		offers     []sources.RawOffer
		fetchErr   error
		wantStatus model.ScanStatus
		want       Result
		offers2    []wantOffer
	}{
		{
			name:       "first scan creates offers and snapshots",
			offers:     []sources.RawOffer{rawSRE, rawPlatform},
			wantStatus: model.ScanOK,
			want:       Result{Fetched: 2, New: 2},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 1},
				{"Platform Engineer (H/F)", model.OfferActive, 1},
			},
		},
		{
			name:       "rescan with same content is a plain sighting",
			offers:     []sources.RawOffer{rawSRE, rawPlatform},
			wantStatus: model.ScanOK,
			want:       Result{Fetched: 2, Seen: 2},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 1},
				{"Platform Engineer (H/F)", model.OfferActive, 1},
			},
		},
		{
			name:       "description edit and missing offer",
			offers:     []sources.RawOffer{rawSREChanged},
			wantStatus: model.ScanOK,
			want:       Result{Fetched: 1, Seen: 1, Disappeared: 1},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 2},
				{"Platform Engineer (H/F)", model.OfferDisappeared, 1},
			},
		},
		{
			name:       "fetch error leaves offers untouched",
			fetchErr:   errors.New("connection refused"),
			wantStatus: model.ScanError,
			want:       Result{},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 2},
				{"Platform Engineer (H/F)", model.OfferDisappeared, 1},
			},
		},
		{
			name:       "blocked source",
			fetchErr:   fmt.Errorf("robots: %w", sources.ErrBlocked),
			wantStatus: model.ScanBlocked,
			want:       Result{},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 2},
				{"Platform Engineer (H/F)", model.OfferDisappeared, 1},
			},
		},
		{
			name:       "disappeared offer comes back, description edit stays active",
			offers:     []sources.RawOffer{rawSREChanged, rawPlatform},
			wantStatus: model.ScanOK,
			want:       Result{Fetched: 2, Seen: 2, Reappeared: 1},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 2},
				{"Platform Engineer (H/F)", model.OfferActive, 1},
			},
		},
		{
			name:       "partial board disappears one offer",
			offers:     []sources.RawOffer{rawSREChanged},
			wantStatus: model.ScanOK,
			want:       Result{Fetched: 1, Seen: 1, Disappeared: 1},
			offers2: []wantOffer{
				{"Site Reliability Engineer", model.OfferActive, 2},
				{"Platform Engineer (H/F)", model.OfferDisappeared, 1},
			},
		},
	}

	for _, st := range steps {
		t.Run(st.name, func(t *testing.T) {
			clk.advance()
			ff.offers[src.ID] = st.offers
			ff.errs[src.ID] = st.fetchErr

			fresh, err := db.GetSource(ctx, sqlDB, src.ID)
			if err != nil {
				t.Fatal(err)
			}
			got := sc.ScanSource(ctx, fresh)
			if got.Status != st.wantStatus {
				t.Fatalf("status = %q (err %v), want %q", got.Status, got.Err, st.wantStatus)
			}
			if (got.Err != nil) != (st.fetchErr != nil) {
				t.Errorf("err = %v", got.Err)
			}
			st.want.SourceID, st.want.SourceName, st.want.Status, st.want.Err = got.SourceID, got.SourceName, got.Status, got.Err
			if got != st.want {
				t.Errorf("result = %+v, want %+v", got, st.want)
			}

			after, _ := db.GetSource(ctx, sqlDB, src.ID)
			if after.LastScanStatus == nil || *after.LastScanStatus != st.wantStatus {
				t.Errorf("last_scan_status = %v, want %q", after.LastScanStatus, st.wantStatus)
			}
			if after.LastScanAt == nil || !after.LastScanAt.Equal(clk.t) {
				t.Errorf("last_scan_at = %v, want %v", after.LastScanAt, clk.t)
			}
			for _, w := range st.offers2 {
				o := offerByTitle(t, sqlDB, w.title)
				if o.OfferState != w.state {
					t.Errorf("%s: state = %q, want %q", w.title, o.OfferState, w.state)
				}
				if n, _ := db.CountSnapshots(ctx, sqlDB, o.ID); n != w.snapshots {
					t.Errorf("%s: snapshots = %d, want %d", w.title, n, w.snapshots)
				}
			}
		})
	}

	// Offers are never deleted and use the configured company.
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
		t.Errorf("offers = %d, want 2", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM companies WHERE name_normalized = 'acme'`); n != 1 {
		t.Errorf("acme company rows = %d, want 1", n)
	}
	sre := offerByTitle(t, sqlDB, "Site Reliability Engineer")
	if sre.RawText == nil || *sre.RawText != rawSREChanged.Description {
		t.Errorf("raw_text = %v, want latest description", sre.RawText)
	}
	if !sre.FirstSeenAt.Before(sre.LastSeenAt) {
		t.Errorf("first_seen %v not before last_seen %v", sre.FirstSeenAt, sre.LastSeenAt)
	}
}

// TestScanRejectsUntrustworthyObservations covers task 1.2: a successful
// fetch that is empty or suspiciously small against the known active offers
// is recorded as an error and changes nothing.
func TestScanRejectsUntrustworthyObservations(t *testing.T) {
	raw := func(i int) sources.RawOffer {
		return sources.RawOffer{
			ExternalUID: fmt.Sprintf("uid-%d", i),
			Title:       fmt.Sprintf("Role %d", i),
			Location:    "Paris",
			URL:         fmt.Sprintf("https://ex.com/jobs/%d", i),
			Description: "desc",
		}
	}
	seed := func(i int) []sources.RawOffer {
		out := make([]sources.RawOffer, i)
		for j := range out {
			out[j] = raw(j)
		}
		return out
	}

	tests := []struct {
		name   string
		seed   []sources.RawOffer
		scan   []sources.RawOffer
		inErr  bool
		reason string
	}{
		{
			name:   "zero items with known offers",
			seed:   seed(2),
			scan:   nil,
			inErr:  true,
			reason: "empty observation",
		},
		{
			name:   "fewer than half of four or more known offers",
			seed:   seed(5),
			scan:   []sources.RawOffer{raw(0), raw(1)},
			inErr:  true,
			reason: "suspicious drop",
		},
		{
			name:   "items without a URL do not count as evidence",
			seed:   seed(2),
			scan:   []sources.RawOffer{{ExternalUID: "x", Title: "No URL"}},
			inErr:  true,
			reason: "zero usable items",
		},
		{
			name:   "exactly half is trustworthy",
			seed:   seed(4),
			scan:   []sources.RawOffer{raw(0), raw(1)},
			inErr:  false,
			reason: "half of four",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sqlDB, sc, ff, clk := setup(t)
			ctx := context.Background()
			src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)

			clk.advance()
			ff.offers[src.ID] = tt.seed
			if r := sc.ScanSource(ctx, src); r.Status != model.ScanOK || r.New != len(tt.seed) {
				t.Fatalf("seed scan = %+v", r)
			}
			// Applied and interview offers make a false disappearance
			// visible as a ghost event.
			offers := make([]model.JobOffer, 0, len(tt.seed))
			for i := range tt.seed {
				offers = append(offers, offerByProvenance(t, sqlDB, src.ID, fmt.Sprintf("uid-%d", i)))
			}
			setAppState(t, sqlDB, offers[0].ID, model.AppApplied, clk.now())
			setAppState(t, sqlDB, offers[1].ID, model.AppInterview, clk.now())
			for i := range offers {
				offers[i], _ = db.GetOffer(ctx, sqlDB, offers[i].ID)
			}
			snapshots := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots`)

			clk.advance()
			ff.offers[src.ID] = tt.scan
			r := sc.ScanSource(ctx, src)

			if tt.inErr {
				if r.Status != model.ScanError || !errors.Is(r.Err, ErrUntrustworthyScan) {
					t.Fatalf("scan = %+v, want error wrapping ErrUntrustworthyScan", r)
				}
				if r.Disappeared != 0 || r.Ghosted != 0 {
					t.Errorf("result = %+v, want no disappearances or ghosts", r)
				}
				after, _ := db.GetSource(ctx, sqlDB, src.ID)
				if after.LastScanStatus == nil || *after.LastScanStatus != model.ScanError {
					t.Errorf("last_scan_status = %v, want error", after.LastScanStatus)
				}
			} else if r.Status != model.ScanOK {
				t.Fatalf("scan = %+v, want ok", r)
			}

			checked := 0
			for _, want := range offers {
				o, err := db.GetOffer(ctx, sqlDB, want.ID)
				if err != nil {
					t.Fatal(err)
				}
				if tt.inErr {
					if o.OfferState != model.OfferActive {
						t.Errorf("offer %d listing state = %q, want active", o.ID, o.OfferState)
					}
					if o.ApplicationState != want.ApplicationState {
						t.Errorf("offer %d state = %q, want %q", o.ID, o.ApplicationState, want.ApplicationState)
					}
					if n := ghostedEvents(t, sqlDB, o.ID); n != 0 {
						t.Errorf("offer %d ghosted events = %d, want 0", o.ID, n)
					}
				}
				checked++
			}
			if checked != len(offers) {
				t.Errorf("checked %d offers, want %d", checked, len(offers))
			}
			if tt.inErr {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots`); n != snapshots {
					t.Errorf("snapshots = %d, want unchanged %d", n, snapshots)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM events WHERE type = 'ghosted'`); n != 0 {
					t.Errorf("ghosted events = %d, want 0", n)
				}
			}
		})
	}
}

// TestScanGuardAllowsSmallSources covers task 1.3: the guard must not reject
// normal small-source shrinkage or a first scan.
func TestScanGuardAllowsSmallSources(t *testing.T) {
	t.Run("two known offers returning one follow disappearance rules", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)

		clk.advance()
		ff.offers[src.ID] = []sources.RawOffer{rawSRE, rawPlatform}
		if r := sc.ScanSource(ctx, src); r.New != 2 {
			t.Fatalf("seed scan = %+v", r)
		}

		clk.advance()
		ff.offers[src.ID] = []sources.RawOffer{rawSRE}
		r := sc.ScanSource(ctx, src)
		if r.Status != model.ScanOK || r.Seen != 1 || r.Disappeared != 1 {
			t.Fatalf("scan = %+v, want ok with 1 disappeared", r)
		}
		if o := offerByTitle(t, sqlDB, rawPlatform.Title); o.OfferState != model.OfferDisappeared {
			t.Errorf("missing offer state = %q, want disappeared", o.OfferState)
		}
		if o := offerByTitle(t, sqlDB, rawSRE.Title); o.OfferState != model.OfferActive {
			t.Errorf("returned offer state = %q, want active", o.OfferState)
		}
	})

	t.Run("first scan of an empty source is applied normally", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Empty", `{"company":"Empty"}`)

		clk.advance()
		ff.offers[src.ID] = nil
		r := sc.ScanSource(ctx, src)
		if r.Status != model.ScanOK || r.Err != nil || r.Fetched != 0 {
			t.Fatalf("first empty scan = %+v, want ok", r)
		}
		after, _ := db.GetSource(ctx, sqlDB, src.ID)
		if after.LastScanStatus == nil || *after.LastScanStatus != model.ScanOK {
			t.Errorf("last_scan_status = %v, want ok", after.LastScanStatus)
		}
	})
}

// TestGhostEventUsesLastSeenTime covers task 1.4: the automatic event is
// dated at the offer's last sighting, while updated_at reflects the scan.
func TestGhostEventUsesLastSeenTime(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	ctx := context.Background()
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawSRE, rawKeep}
	if r := sc.ScanSource(ctx, src); r.New != 2 {
		t.Fatalf("seed scan = %+v", r)
	}
	sre := offerByTitle(t, sqlDB, rawSRE.Title)
	setAppState(t, sqlDB, sre.ID, model.AppApplied, clk.now())
	lastSeen := sre.LastSeenAt

	clk.advance()
	scanAt := clk.now()
	ff.offers[src.ID] = []sources.RawOffer{rawKeep}
	r := sc.ScanSource(ctx, src)
	if r.Disappeared != 1 || r.Ghosted != 1 {
		t.Fatalf("scan = %+v, want 1 disappeared and 1 ghosted", r)
	}

	var occurred string
	if err := sqlDB.QueryRow(`SELECT occurred_at FROM events WHERE offer_id = ? AND type = 'ghosted'`, sre.ID).
		Scan(&occurred); err != nil {
		t.Fatal(err)
	}
	wantSeen := model.FormatTime(lastSeen)
	if occurred != wantSeen {
		t.Errorf("ghosted occurred_at = %q, want last-seen %q", occurred, wantSeen)
	}
	if occurred == model.FormatTime(scanAt) {
		t.Errorf("ghosted occurred_at equals the scan time %q", occurred)
	}

	o, _ := db.GetOffer(ctx, sqlDB, sre.ID)
	if !o.UpdatedAt.Equal(scanAt) {
		t.Errorf("updated_at = %v, want scan time %v", o.UpdatedAt, scanAt)
	}
}

func offerByProvenance(t *testing.T, sqlDB *sql.DB, sourceID int64, uid string) model.JobOffer {
	t.Helper()
	var id int64
	if err := sqlDB.QueryRow(
		`SELECT offer_id FROM job_offer_provenance WHERE source_id = ? AND external_uid = ?`,
		sourceID, uid).Scan(&id); err != nil {
		t.Fatalf("offer for uid %q: %v", uid, err)
	}
	o, err := db.GetOffer(context.Background(), sqlDB, id)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func offerByURL(t *testing.T, sqlDB *sql.DB, sourceID int64, url string) model.JobOffer {
	t.Helper()
	var id int64
	if err := sqlDB.QueryRow(
		`SELECT offer_id FROM job_offer_provenance WHERE source_id = ? AND url = ?`,
		sourceID, url).Scan(&id); err != nil {
		t.Fatalf("offer for url %q: %v", url, err)
	}
	o, err := db.GetOffer(context.Background(), sqlDB, id)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// TestScanIdentity covers the provenance identity contract: the same
// (source, uid) keeps one offer through title, location, company-name and
// description changes; different uids or a missing uid fall back to the
// source URL; and a disappeared offer reopens under the same identity.
func setAppState(t *testing.T, sqlDB *sql.DB, id int64, state model.ApplicationState, now time.Time) {
	t.Helper()
	if err := db.UpdateOfferFields(context.Background(), sqlDB, id, db.OfferUpdate{ApplicationState: &state}, now); err != nil {
		t.Fatalf("set application state %q: %v", state, err)
	}
}

func ghostedEvents(t *testing.T, sqlDB *sql.DB, offerID int64) int {
	t.Helper()
	return count(t, sqlDB, `SELECT COUNT(*) FROM events WHERE offer_id = ? AND type = 'ghosted'`, offerID)
}

func TestScanGhostsDisappearedApplications(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
	ctx := context.Background()

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawSRE, rawPlatform, rawKeep}
	if r := sc.ScanSource(ctx, src); r.New != 3 {
		t.Fatalf("first scan = %+v", r)
	}
	sre := offerByTitle(t, sqlDB, rawSRE.Title)
	platform := offerByTitle(t, sqlDB, rawPlatform.Title)
	setAppState(t, sqlDB, sre.ID, model.AppApplied, clk.now())
	setAppState(t, sqlDB, platform.ID, model.AppInterview, clk.now())

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawKeep}
	r := sc.ScanSource(ctx, src)
	if r.Disappeared != 2 || r.Ghosted != 2 {
		t.Fatalf("scan without the applied offers = %+v, want 2 disappeared and 2 ghosted", r)
	}
	for _, id := range []int64{sre.ID, platform.ID} {
		o, _ := db.GetOffer(ctx, sqlDB, id)
		if o.ApplicationState != model.AppNegative {
			t.Errorf("offer %d state = %q, want negative", id, o.ApplicationState)
		}
		if n := ghostedEvents(t, sqlDB, id); n != 1 {
			t.Errorf("offer %d ghosted events = %d, want 1", id, n)
		}
	}

	// A repeat scan does not recreate the event.
	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawKeep}
	r = sc.ScanSource(ctx, src)
	if r.Disappeared != 0 || r.Ghosted != 0 {
		t.Errorf("repeat scan = %+v, want no disappearances or ghosts", r)
	}
	for _, id := range []int64{sre.ID, platform.ID} {
		if n := ghostedEvents(t, sqlDB, id); n != 1 {
			t.Errorf("offer %d ghosted events after repeat = %d, want 1", id, n)
		}
	}

	// Reappearance keeps the closed state; a later disappearance ghosts
	// again only for the offer the user reopened.
	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawSRE, rawPlatform, rawKeep}
	if r := sc.ScanSource(ctx, src); r.Reappeared != 2 {
		t.Fatalf("reappearance scan = %+v", r)
	}
	setAppState(t, sqlDB, sre.ID, model.AppApplied, clk.now())
	setAppState(t, sqlDB, platform.ID, model.AppOffer, clk.now())

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawKeep}
	r = sc.ScanSource(ctx, src)
	if r.Disappeared != 2 || r.Ghosted != 1 {
		t.Fatalf("second disappearance = %+v, want 2 disappeared and 1 ghosted", r)
	}
	if n := ghostedEvents(t, sqlDB, sre.ID); n != 2 {
		t.Errorf("reopened offer ghosted events = %d, want 2", n)
	}
	// The platform offer was ghosted during the first disappearance; the
	// offer-stage disappearance must not add another event.
	if n := ghostedEvents(t, sqlDB, platform.ID); n != 1 {
		t.Errorf("offer-stage ghosted events = %d, want 1 (no new event)", n)
	}
	if o, _ := db.GetOffer(ctx, sqlDB, platform.ID); o.ApplicationState != model.AppOffer {
		t.Errorf("offer-stage state = %q, want offer", o.ApplicationState)
	}
}

func TestScanDoesNotGhostOtherStates(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
	ctx := context.Background()
	rawOfferStage := sources.RawOffer{ExternalUID: "3", Title: "Offer Stage Role", Location: "Paris",
		URL: "https://ex.com/jobs/3", Description: "An offer."}

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawSRE, rawPlatform, rawOfferStage, rawKeep}
	if r := sc.ScanSource(ctx, src); r.New != 4 {
		t.Fatalf("first scan = %+v", r)
	}
	none := offerByTitle(t, sqlDB, rawSRE.Title)
	saved := offerByTitle(t, sqlDB, rawPlatform.Title)
	offer := offerByTitle(t, sqlDB, rawOfferStage.Title)
	setAppState(t, sqlDB, none.ID, model.AppNone, clk.now())
	setAppState(t, sqlDB, saved.ID, model.AppSaved, clk.now())
	setAppState(t, sqlDB, offer.ID, model.AppOffer, clk.now())

	// Exactly half of four known offers may disappear without tripping the
	// ratio guard.
	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawOfferStage, rawKeep}
	r := sc.ScanSource(ctx, src)
	if r.Disappeared != 2 || r.Ghosted != 0 {
		t.Fatalf("scan = %+v, want 2 disappeared and 0 ghosted", r)
	}
	for _, tc := range []struct {
		id   int64
		want model.ApplicationState
	}{
		{none.ID, model.AppNone},
		{saved.ID, model.AppSaved},
	} {
		o, _ := db.GetOffer(ctx, sqlDB, tc.id)
		if o.OfferState != model.OfferDisappeared || o.ApplicationState != tc.want {
			t.Errorf("offer %d = %q/%q, want disappeared/%q", tc.id, o.OfferState, o.ApplicationState, tc.want)
		}
		if n := ghostedEvents(t, sqlDB, tc.id); n != 0 {
			t.Errorf("offer %d ghosted events = %d, want 0", tc.id, n)
		}
	}

	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawKeep}
	r = sc.ScanSource(ctx, src)
	if r.Disappeared != 1 || r.Ghosted != 0 {
		t.Fatalf("scan = %+v, want 1 disappeared and 0 ghosted", r)
	}
	o, _ := db.GetOffer(ctx, sqlDB, offer.ID)
	if o.OfferState != model.OfferDisappeared || o.ApplicationState != model.AppOffer {
		t.Errorf("offer stage = %q/%q, want disappeared/%q", o.OfferState, o.ApplicationState, model.AppOffer)
	}
	if n := ghostedEvents(t, sqlDB, offer.ID); n != 0 {
		t.Errorf("offer stage ghosted events = %d, want 0", n)
	}
}

func TestScanDoesNotGhostWhileAnotherSourceListsTheOffer(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	s1 := addSource(t, sqlDB, "Acme careers", `{"company":"Acme"}`)
	s2 := addSource(t, sqlDB, "Aggregator", "")
	ctx := context.Background()

	clk.advance()
	ff.offers[s1.ID] = []sources.RawOffer{rawSRE, rawKeep}
	if r := sc.ScanSource(ctx, s1); r.New != 2 {
		t.Fatalf("s1 scan = %+v", r)
	}
	sre := offerByTitle(t, sqlDB, rawSRE.Title)
	setAppState(t, sqlDB, sre.ID, model.AppApplied, clk.now())

	// The aggregator's uid points at the same offer (the merge path creates
	// this link).
	onAggregator := sources.RawOffer{ExternalUID: "agg-1", Title: rawSRE.Title,
		Location: rawSRE.Location, URL: "https://aggregator.example/acme-sre", Company: "Acme"}
	ts := model.FormatTime(clk.now())
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO job_offer_provenance(
		offer_id, source_id, external_uid, url, first_seen_at, last_seen_at) VALUES (?, ?, ?, ?, ?, ?)`,
		sre.ID, s2.ID, onAggregator.ExternalUID, onAggregator.URL, ts, ts); err != nil {
		t.Fatal(err)
	}
	aggOther := sources.RawOffer{ExternalUID: "agg-2", Title: "Other Aggregator Role",
		Location: "Paris", URL: "https://aggregator.example/other", Company: "Acme"}
	ff.offers[s2.ID] = []sources.RawOffer{onAggregator, aggOther}
	clk.advance()
	if r := sc.ScanSource(ctx, s2); r.Status != model.ScanOK {
		t.Fatalf("s2 scan = %+v", r)
	}

	// s1 no longer lists it, but s2's latest scan still does.
	clk.advance()
	ff.offers[s1.ID] = []sources.RawOffer{rawKeep}
	r := sc.ScanSource(ctx, s1)
	if r.Disappeared != 0 || r.Ghosted != 0 {
		t.Fatalf("s1 scan = %+v, want no disappearance while s2 lists it", r)
	}
	if o, _ := db.GetOffer(ctx, sqlDB, sre.ID); o.ApplicationState != model.AppApplied {
		t.Errorf("state = %q, want applied", o.ApplicationState)
	}

	// Once s2 also stops listing it, the offer disappears and is ghosted.
	clk.advance()
	ff.offers[s2.ID] = []sources.RawOffer{aggOther}
	r = sc.ScanSource(ctx, s2)
	if r.Disappeared != 1 || r.Ghosted != 1 {
		t.Fatalf("s2 scan = %+v, want 1 disappeared and 1 ghosted", r)
	}
	if o, _ := db.GetOffer(ctx, sqlDB, sre.ID); o.ApplicationState != model.AppNegative {
		t.Errorf("state = %q, want negative", o.ApplicationState)
	}
}

func TestScanIdentity(t *testing.T) {
	type want struct{ New, Seen, Reappeared, Disappeared int }
	type step struct {
		offers []sources.RawOffer
		want   want
	}
	raw := func(uid, title, location, url, desc string) sources.RawOffer {
		return sources.RawOffer{ExternalUID: uid, Title: title, Location: location, URL: url, Description: desc}
	}
	tests := []struct {
		name  string
		steps []step
		check func(t *testing.T, sqlDB *sql.DB, src model.Source)
	}{
		{
			name: "title edit under the same uid updates the offer",
			steps: []step{
				{[]sources.RawOffer{raw("1", "SRE", "Paris", "https://x/1", "run it")}, want{New: 1}},
				{[]sources.RawOffer{raw("1", "Senior SRE", "Paris", "https://x/1", "run it")}, want{Seen: 1}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
					t.Errorf("offers = %d, want 1", n)
				}
				o := offerByProvenance(t, sqlDB, src.ID, "1")
				if o.Title != "Senior SRE" || o.OfferState != model.OfferActive {
					t.Errorf("offer = %+v, want Senior SRE/active", o)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 1 {
					t.Errorf("snapshots = %d, want 1", n)
				}
			},
		},
		{
			name: "same-title siblings with different uids are two offers",
			steps: []step{
				{[]sources.RawOffer{
					raw("1", "SRE", "Paris", "https://x/1", "one"),
					raw("2", "SRE", "Paris", "https://x/2", "two"),
				}, want{New: 2}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
					t.Errorf("offers = %d, want 2", n)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance WHERE source_id = ?`, src.ID); n != 2 {
					t.Errorf("provenance = %d, want 2", n)
				}
			},
		},
		{
			name: "closed then reopened keeps the same offer",
			steps: []step{
				{[]sources.RawOffer{
					raw("1", "SRE", "Paris", "https://x/1", "d"),
					raw("2", "Other Role", "Paris", "https://x/2", "d"),
				}, want{New: 2}},
				{[]sources.RawOffer{raw("2", "Other Role", "Paris", "https://x/2", "d")}, want{Seen: 1, Disappeared: 1}},
				{[]sources.RawOffer{
					raw("1", "SRE", "Paris", "https://x/1", "d"),
					raw("2", "Other Role", "Paris", "https://x/2", "d"),
				}, want{Seen: 2, Reappeared: 1}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
					t.Errorf("offers = %d, want 2", n)
				}
				o := offerByProvenance(t, sqlDB, src.ID, "1")
				if o.OfferState != model.OfferActive {
					t.Errorf("state = %q, want active", o.OfferState)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 1 {
					t.Errorf("snapshots = %d, want 1", n)
				}
			},
		},
		{
			name: "a different company name under the same uid does not move or duplicate the offer",
			steps: []step{
				{[]sources.RawOffer{{ExternalUID: "1", Company: "Acme", Title: "SRE", Location: "Paris", URL: "https://x/1"}}, want{New: 1}},
				{[]sources.RawOffer{{ExternalUID: "1", Company: "Acme Careers", Title: "SRE", Location: "Paris", URL: "https://x/1"}}, want{Seen: 1}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
					t.Errorf("offers = %d, want 1", n)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM companies`); n != 1 {
					t.Errorf("companies = %d, want 1 (the renamed company was not invented)", n)
				}
				var company string
				if err := sqlDB.QueryRow(`SELECT c.name FROM job_offers o JOIN companies c ON c.id = o.company_id`).Scan(&company); err != nil {
					t.Fatal(err)
				}
				if company != "Acme" {
					t.Errorf("company = %q, want Acme", company)
				}
			},
		},
		{
			name: "no uid falls back to the source url",
			steps: []step{
				{[]sources.RawOffer{raw("", "SRE", "Paris", "https://x/1", "d")}, want{New: 1}},
				{[]sources.RawOffer{raw("", "Senior SRE", "Paris", "https://x/1", "d")}, want{Seen: 1}},
				{[]sources.RawOffer{raw("", "SRE", "Paris", "https://x/2", "d")}, want{New: 1, Disappeared: 1}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
					t.Errorf("offers = %d, want 2", n)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance WHERE source_id = ?`, src.ID); n != 2 {
					t.Errorf("provenance = %d, want 2", n)
				}
				if o := offerByURL(t, sqlDB, src.ID, "https://x/1"); o.Title != "Senior SRE" {
					t.Errorf("title at /1 = %q, want Senior SRE", o.Title)
				}
			},
		},
		{
			name: "description edit keeps the offer active and adds a snapshot",
			steps: []step{
				{[]sources.RawOffer{raw("1", "SRE", "Paris", "https://x/1", "one")}, want{New: 1}},
				{[]sources.RawOffer{raw("1", "SRE", "Paris", "https://x/1", "two")}, want{Seen: 1}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				o := offerByProvenance(t, sqlDB, src.ID, "1")
				if o.OfferState != model.OfferActive {
					t.Errorf("state = %q, want active", o.OfferState)
				}
				if o.RawText == nil || *o.RawText != "two" {
					t.Errorf("raw_text = %v, want two", o.RawText)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 2 {
					t.Errorf("snapshots = %d, want 2", n)
				}
			},
		},
		{
			name: "a new url under the same uid keeps one provenance row",
			steps: []step{
				{[]sources.RawOffer{raw("1", "SRE", "Paris", "https://x/1", "d")}, want{New: 1}},
				{[]sources.RawOffer{raw("1", "SRE", "Paris", "https://x/2", "d")}, want{Seen: 1}},
			},
			check: func(t *testing.T, sqlDB *sql.DB, src model.Source) {
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
					t.Errorf("offers = %d, want 1", n)
				}
				if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance WHERE source_id = ?`, src.ID); n != 1 {
					t.Errorf("provenance = %d, want 1", n)
				}
				var url string
				if err := sqlDB.QueryRow(`SELECT url FROM job_offer_provenance WHERE source_id = ? AND external_uid = '1'`, src.ID).Scan(&url); err != nil {
					t.Fatal(err)
				}
				if url != "https://x/1" {
					t.Errorf("provenance url = %q, want the first-seen https://x/1", url)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sqlDB, sc, ff, clk := setup(t)
			src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
			ctx := context.Background()
			for i, st := range tt.steps {
				clk.advance()
				ff.offers[src.ID] = st.offers
				got := sc.ScanSource(ctx, src)
				if got.Status != model.ScanOK {
					t.Fatalf("step %d: status = %q (err %v)", i, got.Status, got.Err)
				}
				if got.New != st.want.New || got.Seen != st.want.Seen ||
					got.Reappeared != st.want.Reappeared || got.Disappeared != st.want.Disappeared {
					t.Fatalf("step %d: result = %+v, want %+v", i, got, st.want)
				}
			}
			tt.check(t, sqlDB, src)
		})
	}
}

// TestScanIdentityIncludesSource proves that the source is part of the
// identity: the same uid on two sources is two offers until an explicit
// merge links them.
func TestScanIdentityIncludesSource(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	ctx := context.Background()
	s1 := addSource(t, sqlDB, "One", `{"company":"Acme"}`)
	s2 := addSource(t, sqlDB, "Two", `{"company":"Acme"}`)

	clk.advance()
	ff.offers[s1.ID] = []sources.RawOffer{rawSRE}
	if r := sc.ScanSource(ctx, s1); r.New != 1 {
		t.Fatalf("first source = %+v, want 1 new", r)
	}
	clk.advance()
	ff.offers[s2.ID] = []sources.RawOffer{rawSRE}
	if r := sc.ScanSource(ctx, s2); r.New != 1 {
		t.Fatalf("second source = %+v, want 1 new", r)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
		t.Errorf("offers = %d, want 2", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance`); n != 2 {
		t.Errorf("provenance = %d, want 2", n)
	}
}

// TestScanAdoptsManualImportURL covers the manual-URL adoption path: a
// scan miss falls back to a source-less provenance URL, keeps the offer's
// company and application state, and records the scanning source on the
// same provenance row. A different URL still creates a separate offer.
func TestScanAdoptsManualImportURL(t *testing.T) {
	t.Run("manual import then scan", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Acme", `{"company":"Scanned Company"}`)
		const link = "https://x/manual"
		res, err := Import(ctx, sqlDB, ImportInput{
			Company: "Manual Company", Title: "Manual SRE", Location: "Paris", URL: link,
		}, clk.now())
		if err != nil {
			t.Fatal(err)
		}
		setAppState(t, sqlDB, res.OfferID, model.AppApplied, clk.now())

		clk.advance()
		ff.offers[src.ID] = []sources.RawOffer{{
			ExternalUID: "scan-1", Title: "Scanned SRE", Location: "Lyon", URL: link,
			Description: "scan description",
		}}
		got := sc.ScanSource(ctx, src)
		if got.Status != model.ScanOK || got.New != 0 || got.Seen != 1 {
			t.Fatalf("scan = %+v, want one seen offer", got)
		}
		if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
			t.Fatalf("offers = %d, want 1", n)
		}
		o, err := db.GetOffer(ctx, sqlDB, res.OfferID)
		if err != nil {
			t.Fatal(err)
		}
		company, err := db.GetCompany(ctx, sqlDB, *o.CompanyID)
		if err != nil {
			t.Fatal(err)
		}
		if company.Name != "Manual Company" {
			t.Errorf("company = %q, want the manually imported company", company.Name)
		}
		if o.ApplicationState != model.AppApplied {
			t.Errorf("application_state = %q, want applied", o.ApplicationState)
		}
		if o.Title != "Scanned SRE" || o.Location == nil || *o.Location != "Lyon" {
			t.Errorf("sighting title/location = %q/%v, want the scan values", o.Title, o.Location)
		}
		prov, err := db.ListProvenance(ctx, sqlDB, o.ID)
		if err != nil || len(prov) != 1 {
			t.Fatalf("provenance = %+v, err %v", prov, err)
		}
		if prov[0].SourceID == nil || *prov[0].SourceID != src.ID ||
			prov[0].ExternalUID == nil || *prov[0].ExternalUID != "scan-1" ||
			prov[0].URL != link {
			t.Errorf("adopted provenance = %+v, want source %d/uid scan-1", prov[0], src.ID)
		}
	})

	t.Run("incomplete scan adopts manual import URL", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Acme", "")
		const link = "https://x/manual-incomplete"
		manual, err := Import(ctx, sqlDB, ImportInput{
			Company: "Manual Company", Title: "Manual SRE", Location: "Paris", URL: link,
		}, clk.now())
		if err != nil {
			t.Fatal(err)
		}
		setAppState(t, sqlDB, manual.OfferID, model.AppApplied, clk.now())

		clk.advance()
		ff.offers[src.ID] = []sources.RawOffer{{
			ExternalUID: "scan-incomplete", Title: "Scanned SRE", URL: link,
		}}
		got := sc.ScanSource(ctx, src)
		if got.Status != model.ScanOK || got.New != 0 || got.Seen != 1 || got.Incomplete != 0 {
			t.Fatalf("incomplete scan = %+v, want one seen offer and no new incomplete row", got)
		}
		if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
			t.Errorf("offers = %d, want 1", n)
		}
		if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers WHERE incomplete_reason IS NOT NULL`); n != 0 {
			t.Errorf("incomplete offers = %d, want 0", n)
		}
		o, err := db.GetOffer(ctx, sqlDB, manual.OfferID)
		if err != nil {
			t.Fatal(err)
		}
		company, err := db.GetCompany(ctx, sqlDB, *o.CompanyID)
		if err != nil {
			t.Fatal(err)
		}
		if company.Name != "Manual Company" || o.ApplicationState != model.AppApplied || o.Title != "Manual SRE" {
			t.Errorf("adopted offer = company %q title %q state %q, want the manual values",
				company.Name, o.Title, o.ApplicationState)
		}
		prov, err := db.ListProvenance(ctx, sqlDB, o.ID)
		if err != nil || len(prov) != 1 {
			t.Fatalf("provenance = %+v, err %v", prov, err)
		}
		if prov[0].SourceID == nil || *prov[0].SourceID != src.ID ||
			prov[0].ExternalUID == nil || *prov[0].ExternalUID != "scan-incomplete" {
			t.Errorf("adopted provenance = %+v, want the scanning source", prov[0])
		}
	})

	t.Run("scan then manual import", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Acme", `{"company":"Scanned Company"}`)
		const link = "https://x/scanned"
		ff.offers[src.ID] = []sources.RawOffer{{
			ExternalUID: "scan-2", Title: "Scanned SRE", Location: "Lyon", URL: link,
		}}
		clk.advance()
		if got := sc.ScanSource(ctx, src); got.New != 1 {
			t.Fatalf("scan = %+v, want 1 new", got)
		}
		scanned := offerByURL(t, sqlDB, src.ID, link)
		setAppState(t, sqlDB, scanned.ID, model.AppInterview, clk.now())

		clk.advance()
		manual, err := Import(ctx, sqlDB, ImportInput{
			Company: "Manual Company", Title: "Manual SRE", URL: link,
		}, clk.now())
		if err != nil {
			t.Fatal(err)
		}
		if manual.Created || manual.OfferID != scanned.ID {
			t.Errorf("manual import = %+v, want existing offer %d", manual, scanned.ID)
		}
		o, err := db.GetOffer(ctx, sqlDB, scanned.ID)
		if err != nil {
			t.Fatal(err)
		}
		company, err := db.GetCompany(ctx, sqlDB, *o.CompanyID)
		if err != nil {
			t.Fatal(err)
		}
		if company.Name != "Scanned Company" || o.ApplicationState != model.AppInterview {
			t.Errorf("offer after import = company %q state %q, want scanned company/interview",
				company.Name, o.ApplicationState)
		}
		if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
			t.Errorf("offers = %d, want 1", n)
		}
		prov, err := db.ListProvenance(ctx, sqlDB, o.ID)
		if err != nil || len(prov) != 1 {
			t.Fatalf("provenance = %+v, err %v", prov, err)
		}
		if prov[0].SourceID == nil || *prov[0].SourceID != src.ID {
			t.Errorf("manual import removed the source from provenance: %+v", prov[0])
		}
	})

	t.Run("repaired source-less offer", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Acme", `{"company":"Scanned Company"}`)
		const link = "https://x/repaired"
		url := link
		incomplete, err := db.InsertIncompleteOffer(ctx, sqlDB, model.JobOffer{
			Title: "", TitleNormalized: "", URL: &url, RemotePolicy: model.RemoteUnknown,
		}, model.IncompleteMissingTitle, `{"company":"Manual Co","url":"https://x/repaired"}`, clk.now())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.UpsertProvenance(ctx, sqlDB, incomplete.ID, nil, nil, link, clk.now()); err != nil {
			t.Fatal(err)
		}
		company, err := db.CreateCompany(ctx, sqlDB, "Manual Co", nil, clk.now())
		if err != nil {
			t.Fatal(err)
		}
		location := "Paris"
		if _, err := db.RepairOffer(ctx, sqlDB, incomplete.ID, company.ID, "Manual SRE", &location, clk.now()); err != nil {
			t.Fatal(err)
		}
		setAppState(t, sqlDB, incomplete.ID, model.AppApplied, clk.now())

		clk.advance()
		ff.offers[src.ID] = []sources.RawOffer{{
			ExternalUID: "scan-3", Title: "Scanned SRE", Location: "Lyon", URL: link,
		}}
		got := sc.ScanSource(ctx, src)
		if got.Status != model.ScanOK || got.New != 0 || got.Seen != 1 {
			t.Fatalf("scan = %+v, want one seen offer", got)
		}
		o, err := db.GetOffer(ctx, sqlDB, incomplete.ID)
		if err != nil {
			t.Fatal(err)
		}
		if o.Title != "Manual SRE" || o.Location == nil || *o.Location != location {
			t.Errorf("repaired title/location = %q/%v, want Manual SRE/Paris", o.Title, o.Location)
		}
		if o.ApplicationState != model.AppApplied {
			t.Errorf("application_state = %q, want applied", o.ApplicationState)
		}
		prov, err := db.ListProvenance(ctx, sqlDB, o.ID)
		if err != nil || len(prov) != 1 {
			t.Fatalf("provenance = %+v, err %v", prov, err)
		}
		if prov[0].SourceID == nil || *prov[0].SourceID != src.ID ||
			prov[0].ExternalUID == nil || *prov[0].ExternalUID != "scan-3" {
			t.Errorf("repaired provenance = %+v, want the scanning source", prov[0])
		}
	})

	t.Run("different URL still creates an offer", func(t *testing.T) {
		sqlDB, sc, ff, clk := setup(t)
		ctx := context.Background()
		src := addSource(t, sqlDB, "Acme", `{"company":"Scanned Company"}`)
		manual, err := Import(ctx, sqlDB, ImportInput{
			Company: "Manual Company", Title: "Manual SRE", URL: "https://x/one",
		}, clk.now())
		if err != nil {
			t.Fatal(err)
		}
		setAppState(t, sqlDB, manual.OfferID, model.AppApplied, clk.now())

		clk.advance()
		ff.offers[src.ID] = []sources.RawOffer{{
			ExternalUID: "scan-4", Title: "Manual SRE", URL: "https://x/two",
		}}
		got := sc.ScanSource(ctx, src)
		if got.Status != model.ScanOK || got.New != 1 || got.Seen != 0 {
			t.Fatalf("scan = %+v, want a new offer", got)
		}
		if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
			t.Errorf("offers = %d, want 2", n)
		}
		o, err := db.GetOffer(ctx, sqlDB, manual.OfferID)
		if err != nil {
			t.Fatal(err)
		}
		if o.ApplicationState != model.AppApplied {
			t.Errorf("manual offer state changed to %q", o.ApplicationState)
		}
	})
}

// TestScanDoesNotInventCompanyFromSourceName covers task 3.2: the source
// name is no longer a company fallback. An item with no company evidence
// and no config.company is stored incomplete; a declared company is used.
func TestScanDoesNotInventCompanyFromSourceName(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	ctx := context.Background()

	src := addSource(t, sqlDB, "Acme", "")
	ff.offers[src.ID] = []sources.RawOffer{{ExternalUID: "1", Title: "SRE", URL: "https://x/1"}}
	clk.advance()
	r := sc.ScanSource(ctx, src)
	if r.Status != model.ScanOK || r.Skipped != 0 || r.New != 0 || r.Incomplete != 1 {
		t.Fatalf("scan without company = %+v, want 1 incomplete", r)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM companies`); n != 0 {
		t.Errorf("companies = %d, want 0 (the source name was not used)", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
		t.Errorf("offers = %d, want 1 incomplete offer", n)
	}
	var companyID sql.NullInt64
	var reason, raw string
	if err := sqlDB.QueryRow(`SELECT company_id, incomplete_reason, incomplete_raw FROM job_offers`).
		Scan(&companyID, &reason, &raw); err != nil {
		t.Fatal(err)
	}
	if companyID.Valid || reason != string(model.IncompleteMissingCompany) {
		t.Errorf("incomplete offer company/reason = %v/%q, want NULL/missing_company", companyID, reason)
	}
	if !strings.Contains(raw, "https://x/1") || !strings.Contains(raw, "SRE") {
		t.Errorf("incomplete_raw = %s, want the reported title and url", raw)
	}

	declared := addSource(t, sqlDB, "Beta", `{"company":"Beta SAS"}`)
	ff.offers[declared.ID] = []sources.RawOffer{{ExternalUID: "1", Title: "SRE", URL: "https://x/2"}}
	clk.advance()
	r = sc.ScanSource(ctx, declared)
	if r.Status != model.ScanOK || r.New != 1 || r.Skipped != 0 || r.Incomplete != 0 {
		t.Fatalf("scan with config.company = %+v, want 1 new", r)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM companies WHERE name_normalized = 'beta'`); n != 1 {
		t.Errorf("declared company rows = %d, want 1", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 2 {
		t.Errorf("offers = %d, want 2 (one incomplete, one normal)", n)
	}
}

// TestScanIncompleteItems covers task 5: an item missing a title is stored
// with its known company and raw values, a rescan does not duplicate it, and
// a user repair survives later scans (including a later complete sighting).
func TestScanIncompleteItems(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	ctx := context.Background()
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)

	raw := sources.RawOffer{
		ExternalUID: "1", Title: "", Location: "Paris", URL: "https://x/1", Description: "desc",
	}
	ff.offers[src.ID] = []sources.RawOffer{raw}
	clk.advance()
	r := sc.ScanSource(ctx, src)
	if r.Status != model.ScanOK || r.Incomplete != 1 || r.New != 0 || r.Skipped != 0 {
		t.Fatalf("first scan = %+v, want 1 incomplete", r)
	}
	var id int64
	var companyID sql.NullInt64
	var reason, rawJSON, title string
	if err := sqlDB.QueryRow(
		`SELECT id, company_id, title, incomplete_reason, incomplete_raw FROM job_offers`).
		Scan(&id, &companyID, &title, &reason, &rawJSON); err != nil {
		t.Fatal(err)
	}
	if !companyID.Valid || title != "" || reason != string(model.IncompleteMissingTitle) {
		t.Errorf("incomplete offer company/title/reason = %v/%q/%q", companyID, title, reason)
	}
	if !strings.Contains(rawJSON, "https://x/1") || !strings.Contains(rawJSON, `"company":"Acme"`) {
		t.Errorf("incomplete_raw = %s, want the reported values", rawJSON)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance WHERE offer_id = ?`, id); n != 1 {
		t.Errorf("provenance = %d, want 1", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, id); n != 1 {
		t.Errorf("snapshots = %d, want 1", n)
	}

	// A rescan of the same incomplete item only refreshes the sighting.
	clk.advance()
	r = sc.ScanSource(ctx, src)
	if r.Incomplete != 0 || r.Seen != 1 || r.New != 0 {
		t.Fatalf("rescan = %+v, want 1 seen", r)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 1 {
		t.Errorf("offers after rescan = %d, want 1", n)
	}

	// Repair assigns the company and title, clears the reason and keeps the
	// raw values as the durable marker.
	loc := "Paris, France"
	repaired, err := db.RepairOffer(ctx, sqlDB, id, companyID.Int64, "Site Reliability Engineer", &loc, clk.now())
	if err != nil {
		t.Fatalf("RepairOffer: %v", err)
	}
	if repaired.Title != "Site Reliability Engineer" || repaired.IncompleteReason != "" ||
		repaired.IncompleteRaw == nil || repaired.CompanyID == nil {
		t.Errorf("repaired offer = %+v", repaired)
	}
	assertNoStoredScores(t, sqlDB, repaired.ID)

	// A later scan of the same (still unnormalized) item must not overwrite
	// the repair.
	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{raw}
	r = sc.ScanSource(ctx, src)
	if r.Seen != 1 || r.Incomplete != 0 {
		t.Fatalf("scan after repair = %+v, want 1 seen", r)
	}
	got := offerByProvenance(t, sqlDB, src.ID, "1")
	if got.Title != "Site Reliability Engineer" || got.IncompleteReason != "" {
		t.Errorf("repaired offer after rescan = %+v", got)
	}

	// Even a complete sighting must not replace the user's title.
	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{{
		ExternalUID: "1", Title: "Source Title", Location: "Lyon", URL: "https://x/1",
	}}
	r = sc.ScanSource(ctx, src)
	if r.Seen != 1 || r.Incomplete != 0 {
		t.Fatalf("complete sighting after repair = %+v, want 1 seen", r)
	}
	got = offerByProvenance(t, sqlDB, src.ID, "1")
	if got.Title != "Site Reliability Engineer" || got.Location == nil || *got.Location != loc {
		t.Errorf("repaired title/location overwritten: %+v", got)
	}
}

func TestScanAgainstManualDescription(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
	ctx := context.Background()

	ff.offers[src.ID] = []sources.RawOffer{rawSRE}
	if got := sc.ScanSource(ctx, src); got.New != 1 {
		t.Fatalf("first scan = %+v, want 1 new", got)
	}
	o := offerByTitle(t, sqlDB, rawSRE.Title)
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 1 {
		t.Fatalf("snapshots after first scan = %d, want 1", n)
	}

	// A manual edit replaces the text, recomputes the hash and versions it.
	manual := "Manually pasted description."
	clk.advance()
	if err := db.UpdateOfferFields(ctx, sqlDB, o.ID, db.OfferUpdate{Description: &manual}, clk.now()); err != nil {
		t.Fatal(err)
	}
	o = offerByTitle(t, sqlDB, rawSRE.Title)
	if o.RawText == nil || *o.RawText != manual || o.TextHash == nil || *o.TextHash != model.TextHash(manual) {
		t.Fatalf("after manual edit raw_text=%v text_hash=%v", o.RawText, o.TextHash)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 2 {
		t.Fatalf("snapshots after manual edit = %d, want 2", n)
	}

	// A sighting without a description keeps the manual text and state.
	clk.advance()
	noDesc := rawSRE
	noDesc.Description = ""
	ff.offers[src.ID] = []sources.RawOffer{noDesc}
	if got := sc.ScanSource(ctx, src); got.Seen != 1 {
		t.Fatalf("empty-description scan = %+v, want 1 seen", got)
	}
	o = offerByTitle(t, sqlDB, rawSRE.Title)
	if o.RawText == nil || *o.RawText != manual {
		t.Errorf("sighting without description cleared manual text: %v", o.RawText)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 2 {
		t.Errorf("snapshots after empty-description scan = %d, want 2", n)
	}

	// A later source description that differs from the manual text is not
	// special-cased: it records a snapshot and keeps the offer active.
	clk.advance()
	ff.offers[src.ID] = []sources.RawOffer{rawSREChanged}
	if got := sc.ScanSource(ctx, src); got.Seen != 1 {
		t.Fatalf("differing-description scan = %+v, want 1 seen", got)
	}
	o = offerByTitle(t, sqlDB, rawSRE.Title)
	if o.OfferState != model.OfferActive {
		t.Errorf("offer_state = %q, want active", o.OfferState)
	}
	if o.RawText == nil || *o.RawText != rawSREChanged.Description {
		t.Errorf("raw_text = %v, want the source description", o.RawText)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`, o.ID); n != 3 {
		t.Errorf("snapshots after source change = %d, want 3", n)
	}
}

func TestScanDedup(t *testing.T) {
	tests := []struct {
		name          string
		offers        []sources.RawOffer
		wantOffers    int
		wantProv      int
		wantFirstLocs []string // locations of created offers, in ID order
	}{
		{
			name: "same title different location buckets split",
			offers: []sources.RawOffer{
				{ExternalUID: "a", Title: "SRE", Location: "New York, NY", URL: "https://x/a"},
				{ExternalUID: "b", Title: "SRE", Location: "London", URL: "https://x/b"},
				{ExternalUID: "c", Title: "SRE", Location: "Toronto", URL: "https://x/c"},
			},
			wantOffers: 3, wantProv: 3,
			wantFirstLocs: []string{"New York, NY", "London", "Toronto"},
		},
		{
			name: "same title different uids are separate offers",
			offers: []sources.RawOffer{
				{ExternalUID: "a", Title: "SRE", Location: "Paris", URL: "https://x/a", Description: "one"},
				{ExternalUID: "b", Title: "SRE (F/H)", Location: "Paris, France", URL: "https://x/b", Description: "two"},
			},
			wantOffers: 2, wantProv: 2,
			wantFirstLocs: []string{"Paris", "Paris, France"},
		},
		{
			name: "unknown location with a different uid is a separate offer",
			offers: []sources.RawOffer{
				{ExternalUID: "a", Title: "SRE", Location: "Paris", URL: "https://x/a"},
				{ExternalUID: "b", Title: "SRE", Location: "", URL: "https://x/b"},
			},
			wantOffers: 2, wantProv: 2,
			wantFirstLocs: []string{"Paris", ""},
		},
		{
			name: "same url twice is one provenance row",
			offers: []sources.RawOffer{
				{ExternalUID: "a", Title: "SRE", URL: "https://x/a"},
				{ExternalUID: "a", Title: "SRE", URL: "https://x/a"},
			},
			wantOffers: 1, wantProv: 1,
			wantFirstLocs: []string{""},
		},
		{
			name: "missing title is stored incomplete, missing url is skipped",
			offers: []sources.RawOffer{
				{ExternalUID: "a", Title: "", URL: "https://x/a"},
				{ExternalUID: "b", Title: "SRE", URL: ""},
			},
			wantOffers: 1, wantProv: 1,
			wantFirstLocs: []string{""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sqlDB, sc, ff, _ := setup(t)
			src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
			ff.offers[src.ID] = tt.offers
			res := sc.ScanSource(context.Background(), src)
			if res.Status != model.ScanOK {
				t.Fatalf("scan: %v", res.Err)
			}
			if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != tt.wantOffers {
				t.Errorf("offers = %d, want %d", n, tt.wantOffers)
			}
			if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance WHERE source_id = ?`, src.ID); n != tt.wantProv {
				t.Errorf("provenance = %d, want %d", n, tt.wantProv)
			}
			rows, err := sqlDB.Query(`SELECT COALESCE(location, '') FROM job_offers ORDER BY id`)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var locs []string
			for rows.Next() {
				var l string
				rows.Scan(&l)
				locs = append(locs, l)
			}
			if strings.Join(locs, "|") != strings.Join(tt.wantFirstLocs, "|") {
				t.Errorf("locations = %q, want %q", locs, tt.wantFirstLocs)
			}

			// A second identical scan must be stable: no new offers, no changes.
			res2 := sc.ScanSource(context.Background(), src)
			if res2.New != 0 || res2.Disappeared != 0 {
				t.Errorf("rescan not stable: %+v", res2)
			}
		})
	}
}

func TestScanCrossSourceDisappearance(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	ctx := context.Background()
	s1 := addSource(t, sqlDB, "Acme careers", `{"company":"Acme"}`)
	s2 := addSource(t, sqlDB, "Aggregator", "")

	// The company site creates the offer.
	ff.offers[s1.ID] = []sources.RawOffer{rawSRE, rawKeep}
	clk.advance()
	if r := sc.ScanSource(ctx, s1); r.Status != model.ScanOK {
		t.Fatal(r.Err)
	}
	offer := offerByTitle(t, sqlDB, rawSRE.Title)

	// A cross-source link is explicit (the merge path creates it): the
	// aggregator's own uid points at the same offer.
	onAggregator := sources.RawOffer{ExternalUID: "agg-1", Title: "Site Reliability Engineer",
		Location: "Paris, France", URL: "https://aggregator.example/acme-sre", Company: "ACME Inc."}
	ts := model.FormatTime(clk.now())
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO job_offer_provenance(
		offer_id, source_id, external_uid, url, first_seen_at, last_seen_at) VALUES (?, ?, ?, ?, ?, ?)`,
		offer.ID, s2.ID, onAggregator.ExternalUID, onAggregator.URL, ts, ts); err != nil {
		t.Fatal(err)
	}
	aggOther := sources.RawOffer{ExternalUID: "agg-2", Title: "Other Aggregator Role",
		Location: "Paris", URL: "https://aggregator.example/other", Company: "ACME Inc."}

	ff.offers[s2.ID] = []sources.RawOffer{onAggregator, aggOther}
	clk.advance()
	if r := sc.ScanSource(ctx, s2); r.Status != model.ScanOK {
		t.Fatal(r.Err)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 3 {
		t.Fatalf("offers = %d, want 3 (the aggregator uid resolved to the same offer)", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance`); n != 4 {
		t.Fatalf("provenance = %d, want 4", n)
	}

	// Gone from the company site but still on the aggregator: stays active.
	clk.advance()
	ff.offers[s1.ID] = []sources.RawOffer{rawKeep}
	if r := sc.ScanSource(ctx, s1); r.Disappeared != 0 {
		t.Errorf("disappeared = %d, want 0 while another source still lists it", r.Disappeared)
	}
	if o := offerByTitle(t, sqlDB, rawSRE.Title); o.OfferState != model.OfferActive {
		t.Errorf("state = %q, want active", o.OfferState)
	}

	// Gone from the aggregator too: disappeared.
	clk.advance()
	ff.offers[s2.ID] = []sources.RawOffer{aggOther}
	if r := sc.ScanSource(ctx, s2); r.Disappeared != 1 {
		t.Errorf("disappeared = %d, want 1", r.Disappeared)
	}
	if o := offerByTitle(t, sqlDB, rawSRE.Title); o.OfferState != model.OfferDisappeared {
		t.Errorf("state = %q, want disappeared", o.OfferState)
	}
}

func TestScanAll(t *testing.T) {
	sqlDB, sc, ff, _ := setup(t)
	ctx := context.Background()
	bad := addSource(t, sqlDB, "Broken", "")
	good := addSource(t, sqlDB, "Good", `{"company":"Good"}`)
	disabled, err := db.InsertSource(ctx, sqlDB, model.Source{Name: "Off", URL: "https://x", Type: model.SourceLever}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ff.errs[bad.ID] = errors.New("boom")
	ff.offers[good.ID] = []sources.RawOffer{rawSRE}

	results, err := sc.ScanAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want 2 (disabled source skipped)", len(results))
	}
	if results[0].Status != model.ScanError || results[1].Status != model.ScanOK || results[1].New != 1 {
		t.Errorf("results = %+v", results)
	}
	if s, _ := db.GetSource(ctx, sqlDB, disabled.ID); s.LastScanAt != nil {
		t.Error("disabled source was scanned")
	}
}

func TestScanNotImplementedIsSkipped(t *testing.T) {
	sqlDB, sc, _, _ := setup(t)
	ctx := context.Background()
	src, err := db.InsertSource(ctx, sqlDB, model.Source{Name: "Feed", URL: "https://x/rss", Type: model.SourceRSS, Enabled: true}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	sc.Fetcher = sources.Registry{}
	r := sc.ScanSource(ctx, src)
	if r.Status != "" || !errors.Is(r.Err, sources.ErrNotImplemented) {
		t.Errorf("result = %+v", r)
	}
	if s, _ := db.GetSource(ctx, sqlDB, src.ID); s.LastScanAt != nil || s.LastScanStatus != nil {
		t.Error("skipped source got a scan status")
	}
}

// End-to-end through the real Lever adapter and recorded fixture: three
// postings with the same title in different cities become three offers.
func TestScanWithLeverFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "sources", "testdata", "lever_postings.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.Write([]byte("User-agent: *\nAllow: /\n"))
			return
		}
		w.Write(body)
	}))
	defer srv.Close()

	sqlDB, sc, _, _ := setup(t)
	ctx := context.Background()
	client := sources.NewClient()
	client.DefaultInterval = time.Millisecond
	sc.Fetcher = &sources.Lever{Client: client, BaseURL: srv.URL}
	src, err := db.InsertSource(ctx, sqlDB, model.Source{
		Name: "Spotify", URL: "https://jobs.lever.co/spotify", Type: model.SourceLever, ConfigJSON: `{"company":"Spotify"}`, Enabled: true,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	r := sc.ScanSource(ctx, src)
	if r.Status != model.ScanOK || r.New != 3 {
		t.Fatalf("result = %+v", r)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offers`); n != 3 {
		t.Errorf("offers = %d, want 3", n)
	}
	if n := count(t, sqlDB, `SELECT COUNT(*) FROM job_offer_provenance WHERE external_uid IS NOT NULL`); n != 3 {
		t.Errorf("provenance with uid = %d, want 3", n)
	}
}

// TestScanStoresFactsOnly checks that a scan stores the offer facts and
// the derived remote policy, and writes no title/location score.
func TestScanStoresFactsOnly(t *testing.T) {
	sqlDB, sc, ff, _ := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
	ff.offers[src.ID] = []sources.RawOffer{rawSRE, rawPlatform}
	if r := sc.ScanSource(context.Background(), src); r.Status != model.ScanOK {
		t.Fatal(r.Err)
	}
	sre := offerByTitle(t, sqlDB, rawSRE.Title)
	if sre.Location == nil || *sre.Location != "Paris, France" {
		t.Errorf("SRE location = %v", sre.Location)
	}
	if sre.RemotePolicy != model.RemoteUnknown {
		t.Errorf("SRE remote_policy = %q, want unknown", sre.RemotePolicy)
	}
	if sre.RawText == nil || *sre.RawText != rawSRE.Description {
		t.Errorf("SRE description = %v", sre.RawText)
	}
	platform := offerByTitle(t, sqlDB, rawPlatform.Title)
	if platform.RemotePolicy != model.RemoteFull {
		t.Errorf("platform remote_policy = %q, want remote", platform.RemotePolicy)
	}
	assertNoStoredScores(t, sqlDB, sre.ID)
	assertNoStoredScores(t, sqlDB, platform.ID)
}

// TestScanRederivesRemotePolicyOnSightingUpdate checks that a later
// sighting updates the location and re-derives the policy fact.
func TestScanRederivesRemotePolicyOnSightingUpdate(t *testing.T) {
	sqlDB, sc, ff, clk := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
	ff.offers[src.ID] = []sources.RawOffer{rawSRE}
	ctx := context.Background()
	if r := sc.ScanSource(ctx, src); r.Status != model.ScanOK {
		t.Fatal(r.Err)
	}
	if got := offerByTitle(t, sqlDB, rawSRE.Title); got.RemotePolicy != model.RemoteUnknown {
		t.Fatalf("first policy = %q, want unknown", got.RemotePolicy)
	}

	changed := rawSRE
	changed.Location = "Remote - France"
	ff.offers[src.ID] = []sources.RawOffer{changed}
	clk.advance()
	if r := sc.ScanSource(ctx, src); r.Status != model.ScanOK || r.Seen != 1 {
		t.Fatalf("rescan = %+v", r)
	}
	got := offerByTitle(t, sqlDB, rawSRE.Title)
	if got.RemotePolicy != model.RemoteFull {
		t.Errorf("policy after location edit = %q, want remote", got.RemotePolicy)
	}
	assertNoStoredScores(t, sqlDB, got.ID)
}

// assertNoStoredScores fails when a scan or ingestion path wrote the
// deprecated legacy score columns.
func assertNoStoredScores(t *testing.T, sqlDB *sql.DB, offerID int64) {
	t.Helper()
	var titleConf, locConf sql.NullInt64
	var reasons sql.NullString
	if err := sqlDB.QueryRow(
		`SELECT title_confidence, location_confidence, match_reasons_json FROM job_offers WHERE id = ?`,
		offerID).Scan(&titleConf, &locConf, &reasons); err != nil {
		t.Fatal(err)
	}
	if titleConf.Valid || locConf.Valid || reasons.Valid {
		t.Errorf("offer %d stored legacy scores: title=%v location=%v reasons=%v",
			offerID, titleConf, locConf, reasons)
	}
}

// TestScanPassesKnownDescriptions verifies the pipeline gives the adapter
// the descriptions already stored for the source, and that a later
// sighting without text does not erase them.
func TestScanPassesKnownDescriptions(t *testing.T) {
	sqlDB, sc, ff, _ := setup(t)
	src := addSource(t, sqlDB, "Acme", `{"company":"Acme"}`)
	ctx := context.Background()

	ff.offers[src.ID] = []sources.RawOffer{rawSRE}
	if r := sc.ScanSource(ctx, src); r.Err != nil || r.New != 1 {
		t.Fatalf("first scan = %+v, want one new offer", r)
	}

	// The adapter now reports the same uid without a description, as a
	// WTTJ hit whose index text is blank would.
	noText := rawSRE
	noText.Description = ""
	ff.offers[src.ID] = []sources.RawOffer{noText}
	if r := sc.ScanSource(ctx, src); r.Err != nil || r.Seen != 1 {
		t.Fatalf("second scan = %+v, want one seen offer", r)
	}
	if got := ff.known[src.ID]["1"]; got != "Run Kubernetes." {
		t.Fatalf("known description = %q, want the stored text", got)
	}
	var raw string
	if err := sqlDB.QueryRow(`SELECT raw_text FROM job_offers WHERE title = ?`, rawSRE.Title).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw != "Run Kubernetes." {
		t.Errorf("stored description = %q, want it preserved", raw)
	}
}
