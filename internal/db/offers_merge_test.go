package db

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stepbeta/jobwatch/internal/model"
)

func seedMergeOffer(t *testing.T, q Querier, company model.Company, title, location string) model.JobOffer {
	t.Helper()
	ctx := context.Background()
	o := model.JobOffer{
		CompanyID:       &company.ID,
		Title:           title,
		TitleNormalized: model.NormalizeTitle(title),
		Fingerprint:     model.Fingerprint(company.NameNormalized, model.NormalizeTitle(title), ""),
	}
	if location != "" {
		o.Location = &location
	}
	o, err := InsertOffer(ctx, q, o, time.Now().UTC())
	if err != nil {
		t.Fatalf("insert offer %q: %v", title, err)
	}
	return o
}

func TestMergeOffersMovesEverything(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	company, err := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	target := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	source := seedMergeOffer(t, sqlDB, company, "SRE - Platform", "Lyon")
	if _, err := sqlDB.ExecContext(ctx,
		`UPDATE job_offers SET application_state = 'applied', offer_state = 'disappeared' WHERE id = ?`, source.ID); err != nil {
		t.Fatal(err)
	}

	for _, p := range []struct {
		offer model.JobOffer
		url   string
	}{{target, "https://ex.com/a"}, {source, "https://ex.com/b"}} {
		if _, err := UpsertProvenance(ctx, sqlDB, p.offer.ID, nil, nil, p.url, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := InsertEvent(ctx, sqlDB, model.Event{
		OfferID: source.ID, Type: model.EventCVSent, OccurredAt: now,
	}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := InsertNote(ctx, sqlDB, model.Note{
		EntityType: model.EntityOffer, EntityID: source.ID, Body: "moved note",
	}, now); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{source.ID, target.ID} {
		if err := InsertSnapshot(ctx, sqlDB, id, "description", now); err != nil {
			t.Fatal(err)
		}
	}
	targetMarie, err := CreateOfferContact(ctx, sqlDB, target.ID, ContactInput{Name: "Marie"}, now)
	if err != nil {
		t.Fatal(err)
	}
	var sourceContacts []int64
	for _, name := range []string{"Jean", "Zoé"} {
		c, err := CreateOfferContact(ctx, sqlDB, source.ID, ContactInput{Name: name}, now.Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		sourceContacts = append(sourceContacts, c.ID)
	}

	res, err := MergeOffers(ctx, sqlDB, source.ID, target.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.MergedOfferID != source.ID || res.MovedProvenance != 1 || res.MovedEvents != 1 ||
		res.MovedNotes != 1 || res.MovedSnapshots != 1 || res.MovedContacts != 2 {
		t.Errorf("merge result = %+v", res)
	}
	if _, err := GetOffer(ctx, sqlDB, source.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("absorbed offer still exists: %v", err)
	}
	merged, err := GetOffer(ctx, sqlDB, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if merged.OfferState != model.OfferActive {
		t.Errorf("offer_state = %q, want active", merged.OfferState)
	}
	if merged.ApplicationState != model.AppApplied {
		t.Errorf("application_state = %q, want applied", merged.ApplicationState)
	}
	prov, err := ListProvenance(ctx, sqlDB, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prov) != 2 {
		t.Errorf("provenance = %+v", prov)
	}
	events, err := ListEvents(ctx, sqlDB, target.ID)
	if err != nil || len(events) != 1 {
		t.Errorf("events = %+v, err %v", events, err)
	}
	notes, err := ListNotes(ctx, sqlDB, model.EntityOffer, target.ID)
	if err != nil || len(notes) != 1 {
		t.Errorf("notes = %+v, err %v", notes, err)
	}
	if n, err := CountSnapshots(ctx, sqlDB, target.ID); err != nil || n != 2 {
		t.Errorf("snapshots = %d, err %v", n, err)
	}
	contacts, err := ListOfferContacts(ctx, sqlDB, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(contacts) != 3 || contacts[0].ID != targetMarie.ID ||
		contacts[1].ID != sourceContacts[0] || contacts[2].ID != sourceContacts[1] {
		t.Errorf("contacts after merge = %+v, want target first then source contacts", contacts)
	}
	if n := countRows(t, sqlDB, `SELECT COUNT(*) FROM offer_contacts WHERE offer_id = ?`, source.ID); n != 0 {
		t.Errorf("contacts still attached to the absorbed offer = %d, want 0", n)
	}
	if merged.RemotePolicy != model.RemoteUnknown {
		t.Errorf("merged remote_policy = %q, want unknown", merged.RemotePolicy)
	}
	assertNoLegacyScores(t, sqlDB, target.ID)
}

func TestMergeOffersCollapsesDuplicateURLs(t *testing.T) {
	// The two live duplicate shapes are a scanned offer merged into a
	// manual import (3361 -> 3365) and the reverse (3365 -> 3361).
	tests := []struct {
		name          string
		sourceSourced bool
		targetSourced bool
	}{
		{name: "scanned offer into manual import (3361 -> 3365)", sourceSourced: true, targetSourced: false},
		{name: "manual import into scanned offer (3365 -> 3361)", sourceSourced: false, targetSourced: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sqlDB := openTest(t)
			ctx := context.Background()
			now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
			company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
			target := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
			source := seedMergeOffer(t, sqlDB, company, "SRE - Platform", "Lyon")
			scanSource, err := InsertSource(ctx, sqlDB, model.Source{
				Name: "Acme board", URL: "https://ex.com/board", Type: model.SourceGreenhouse, Enabled: true,
			}, now)
			if err != nil {
				t.Fatal(err)
			}
			uid := "scan-uid"
			provArgs := func(sourced bool) (*int64, *string) {
				if !sourced {
					return nil, nil
				}
				return &scanSource.ID, &uid
			}
			targetSource, targetUID := provArgs(tt.targetSourced)
			if _, err := UpsertProvenance(ctx, sqlDB, target.ID, targetSource, targetUID, "https://ex.com/same", now); err != nil {
				t.Fatal(err)
			}
			sourceSource, sourceUID := provArgs(tt.sourceSourced)
			if _, err := UpsertProvenance(ctx, sqlDB, source.ID, sourceSource, sourceUID, "https://ex.com/same", now.Add(-time.Hour)); err != nil {
				t.Fatal(err)
			}
			if _, err := sqlDB.ExecContext(ctx,
				`UPDATE job_offer_provenance SET first_seen_at = ? WHERE offer_id = ?`,
				model.FormatTime(now.Add(-48*time.Hour)), source.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := sqlDB.ExecContext(ctx,
				`UPDATE job_offer_provenance SET first_seen_at = ?, last_seen_at = ? WHERE offer_id = ?`,
				model.FormatTime(now.Add(-24*time.Hour)), model.FormatTime(now), target.ID); err != nil {
				t.Fatal(err)
			}
			res, err := MergeOffers(ctx, sqlDB, source.ID, target.ID, now)
			if err != nil {
				t.Fatal(err)
			}
			if res.MovedProvenance != 1 {
				t.Errorf("moved provenance = %d, want 1", res.MovedProvenance)
			}
			prov, err := ListProvenance(ctx, sqlDB, target.ID)
			if err != nil || len(prov) != 1 {
				t.Fatalf("provenance = %+v, err %v", prov, err)
			}
			if prov[0].SourceID == nil || *prov[0].SourceID != scanSource.ID ||
				prov[0].ExternalUID == nil || *prov[0].ExternalUID != uid {
				t.Errorf("provenance source/uid = %+v, want the kept/absorbed source %d/uid %q",
					prov[0], scanSource.ID, uid)
			}
			if !prov[0].FirstSeenAt.Equal(now.Add(-48 * time.Hour)) {
				t.Errorf("first_seen = %v, want earliest", prov[0].FirstSeenAt)
			}
			if !prov[0].LastSeenAt.Equal(now) {
				t.Errorf("last_seen = %v, want latest", prov[0].LastSeenAt)
			}
		})
	}
}

// TestMergeOffersRollbackKeepsContacts forces the final offer delete to
// fail and proves the contact move is part of the same transaction.
func TestMergeOffersRollbackKeepsContacts(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	target := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	source := seedMergeOffer(t, sqlDB, company, "SRE - Platform", "Lyon")
	if _, err := UpsertProvenance(ctx, sqlDB, target.ID, nil, nil, "https://ex.com/a", now); err != nil {
		t.Fatal(err)
	}
	if _, err := UpsertProvenance(ctx, sqlDB, source.ID, nil, nil, "https://ex.com/b", now); err != nil {
		t.Fatal(err)
	}
	targetContact, err := CreateOfferContact(ctx, sqlDB, target.ID, ContactInput{Name: "Marie"}, now)
	if err != nil {
		t.Fatal(err)
	}
	sourceContact, err := CreateOfferContact(ctx, sqlDB, source.ID, ContactInput{Name: "Jean"}, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, offer := range []model.JobOffer{target, source} {
		if _, err := InsertEvent(ctx, sqlDB, model.Event{
			OfferID: offer.ID, Type: model.EventCVSent, OccurredAt: now,
		}, now); err != nil {
			t.Fatal(err)
		}
		if _, err := InsertNote(ctx, sqlDB, model.Note{
			EntityType: model.EntityOffer, EntityID: offer.ID, Body: "before failed merge",
		}, now); err != nil {
			t.Fatal(err)
		}
		if err := InsertSnapshot(ctx, sqlDB, offer.ID, "before failed merge", now); err != nil {
			t.Fatal(err)
		}
		if _, err := AttachOfferDocument(ctx, sqlDB, offer.ID, model.AttachmentCV,
			"cv.pdf", attachmentContent("cv-"+strconv.FormatInt(offer.ID, 10)), model.PDFMetadata{}, now); err != nil {
			t.Fatal(err)
		}
		state := model.AppApplied
		if offer.ID == target.ID {
			state = model.AppInterview
		}
		if err := UpdateOfferFields(ctx, sqlDB, offer.ID, OfferUpdate{ApplicationState: &state}, now); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := sqlDB.ExecContext(ctx, `CREATE TRIGGER abort_merge BEFORE DELETE ON job_offers
		WHEN OLD.id = `+strconv.FormatInt(source.ID, 10)+`
		BEGIN SELECT RAISE(ABORT, 'test abort'); END`); err != nil {
		t.Fatal(err)
	}

	if _, err := MergeOffers(ctx, sqlDB, source.ID, target.ID, now); err == nil {
		t.Fatal("merge succeeded despite the abort trigger")
	}

	if _, err := GetOffer(ctx, sqlDB, source.ID); err != nil {
		t.Errorf("absorbed offer vanished after a failed merge: %v", err)
	}
	childChecks := []struct {
		name  string
		query string
	}{
		{"events", `SELECT COUNT(*) FROM events WHERE offer_id = ?`},
		{"notes", `SELECT COUNT(*) FROM notes WHERE entity_type = 'offer' AND entity_id = ?`},
		{"snapshots", `SELECT COUNT(*) FROM snapshots WHERE offer_id = ?`},
		{"attachments", `SELECT COUNT(*) FROM offer_attachments WHERE offer_id = ?`},
		{"provenance", `SELECT COUNT(*) FROM job_offer_provenance WHERE offer_id = ?`},
		{"state changes", `SELECT COUNT(*) FROM state_changes WHERE offer_id = ?`},
	}
	for _, check := range childChecks {
		for _, offer := range []model.JobOffer{target, source} {
			if got := countRows(t, sqlDB, check.query, offer.ID); got != 1 {
				t.Errorf("%s of offer %d after a failed merge = %d, want 1", check.name, offer.ID, got)
			}
		}
	}
	targetContacts, err := ListOfferContacts(ctx, sqlDB, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(targetContacts) != 1 || targetContacts[0].ID != targetContact.ID {
		t.Errorf("target contacts after a failed merge = %+v, want only %d", targetContacts, targetContact.ID)
	}
	sourceContacts, err := ListOfferContacts(ctx, sqlDB, source.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sourceContacts) != 1 || sourceContacts[0].ID != sourceContact.ID {
		t.Errorf("source contacts after a failed merge = %+v, want only %d", sourceContacts, sourceContact.ID)
	}
}

func TestMergeOffersValidation(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Now().UTC()
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	o := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	if _, err := MergeOffers(ctx, sqlDB, o.ID, o.ID, now); !errors.Is(err, ErrOfferMergeSelf) {
		t.Errorf("self merge err = %v", err)
	}
	if _, err := MergeOffers(ctx, sqlDB, o.ID, 999, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing target err = %v", err)
	}
}

func TestSplitOfferMovesProvenance(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	original := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	for _, url := range []string{"https://ex.com/a", "https://ex.com/b"} {
		if _, err := UpsertProvenance(ctx, sqlDB, original.ID, nil, nil, url, now); err != nil {
			t.Fatal(err)
		}
	}
	prov, _ := ListProvenance(ctx, sqlDB, original.ID)
	if len(prov) != 2 {
		t.Fatal(prov)
	}
	contact, err := CreateOfferContact(ctx, sqlDB, original.ID, ContactInput{Name: "Marie"}, now)
	if err != nil {
		t.Fatal(err)
	}
	lyon := "Lyon, France"
	res, err := SplitOffer(ctx, sqlDB, original.ID, OfferSplitInput{
		ProvenanceIDs: []int64{prov[1].ID},
		Location:      &lyon,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedProvenance != 1 {
		t.Errorf("moved = %d", res.MovedProvenance)
	}
	if res.Offer.ID == original.ID || res.Offer.Location == nil || *res.Offer.Location != lyon {
		t.Errorf("new offer = %+v", res.Offer)
	}
	if want := model.Fingerprint(company.NameNormalized, model.NormalizeTitle("SRE"), ""); res.Offer.Fingerprint != want {
		t.Errorf("new offer fingerprint = %q, want base %q", res.Offer.Fingerprint, want)
	}
	if res.Offer.URL == nil || *res.Offer.URL != "https://ex.com/b" {
		t.Errorf("new offer URL = %v", res.Offer.URL)
	}
	remaining, _ := ListProvenance(ctx, sqlDB, original.ID)
	if len(remaining) != 1 || remaining[0].URL != "https://ex.com/a" {
		t.Errorf("remaining provenance = %+v", remaining)
	}
	originalContacts, err := ListOfferContacts(ctx, sqlDB, original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(originalContacts) != 1 || originalContacts[0].ID != contact.ID {
		t.Errorf("original contacts after split = %+v, want %d", originalContacts, contact.ID)
	}
	newContacts, err := ListOfferContacts(ctx, sqlDB, res.Offer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(newContacts) != 0 {
		t.Errorf("split offer copied contacts: %+v", newContacts)
	}
	if n, _ := ListProvenance(ctx, sqlDB, res.Offer.ID); len(n) != 1 {
		t.Errorf("new provenance = %+v", n)
	}
	if res.Offer.RemotePolicy != model.RemoteUnknown {
		t.Errorf("split remote_policy = %q, want unknown", res.Offer.RemotePolicy)
	}
	assertNoLegacyScores(t, sqlDB, res.Offer.ID)
}

func TestSplitOfferValidation(t *testing.T) {
	sqlDB := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	company, _ := CreateCompany(ctx, sqlDB, "Acme", nil, now)
	original := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	for _, url := range []string{"https://ex.com/a", "https://ex.com/b"} {
		if _, err := UpsertProvenance(ctx, sqlDB, original.ID, nil, nil, url, now); err != nil {
			t.Fatal(err)
		}
	}
	prov, _ := ListProvenance(ctx, sqlDB, original.ID)

	if _, err := SplitOffer(ctx, sqlDB, original.ID, OfferSplitInput{}, now); !errors.Is(err, ErrOfferSplitNoProvenance) {
		t.Errorf("no provenance err = %v", err)
	}
	// Same title and location is allowed: identity is the provenance row.
	sameOriginal := seedMergeOffer(t, sqlDB, company, "SRE", "Paris")
	for _, url := range []string{"https://ex.com/same-a", "https://ex.com/same-b"} {
		if _, err := UpsertProvenance(ctx, sqlDB, sameOriginal.ID, nil, nil, url, now); err != nil {
			t.Fatal(err)
		}
	}
	sameProv, _ := ListProvenance(ctx, sqlDB, sameOriginal.ID)
	sameRes, err := SplitOffer(ctx, sqlDB, sameOriginal.ID, OfferSplitInput{
		ProvenanceIDs: []int64{sameProv[0].ID},
	}, now)
	if err != nil {
		t.Fatalf("same-title split: %v", err)
	}
	if sameRes.Offer.Title != "SRE" || sameRes.Offer.Location == nil || *sameRes.Offer.Location != "Paris" {
		t.Errorf("same-title split offer = %+v", sameRes.Offer)
	}
	// All links cannot move away.
	ids := []int64{prov[0].ID, prov[1].ID}
	if _, err := SplitOffer(ctx, sqlDB, original.ID, OfferSplitInput{
		ProvenanceIDs: ids, Title: "SRE - Payments",
	}, now); !errors.Is(err, ErrOfferSplitLastLink) {
		t.Errorf("last link err = %v", err)
	}
	// Foreign provenance row is rejected.
	other := seedMergeOffer(t, sqlDB, company, "Other", "")
	if _, err := UpsertProvenance(ctx, sqlDB, other.ID, nil, nil, "https://ex.com/other", now); err != nil {
		t.Fatal(err)
	}
	otherProv, _ := ListProvenance(ctx, sqlDB, other.ID)
	if _, err := SplitOffer(ctx, sqlDB, original.ID, OfferSplitInput{
		ProvenanceIDs: []int64{otherProv[0].ID}, Title: "SRE - Payments",
	}, now); !errors.Is(err, ErrOfferSplitProvenance) {
		t.Errorf("foreign provenance err = %v", err)
	}
}

// assertNoLegacyScores fails when a write path stored the deprecated
// title/location score columns.
func assertNoLegacyScores(t *testing.T, sqlDB *sql.DB, offerID int64) {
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
