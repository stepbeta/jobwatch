package classify

import (
	"reflect"
	"testing"

	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/places"
)

// fixtureVocabulary mirrors the seeded graph on the places these tests
// use. Europe carries both axes; cities and countries live only; CET and
// the globe window only.
func fixtureVocabulary(t *testing.T) *places.Vocabulary {
	t.Helper()
	parent := func(id int64) *int64 { return &id }
	v, err := places.NewVocabulary([]places.Place{
		{ID: 1, Name: "Globe", Kind: places.KindGlobe},
		{ID: 2, ParentID: parent(1), Name: "Europe", Kind: places.KindRegion},
		{ID: 3, ParentID: parent(2), Name: "France", Kind: places.KindCountry},
		{ID: 4, ParentID: parent(3), Name: "Paris", Kind: places.KindCity},
		{ID: 5, ParentID: parent(2), Name: "Germany", Kind: places.KindCountry},
		{ID: 6, ParentID: parent(5), Name: "Berlin", Kind: places.KindCity},
		{ID: 7, ParentID: parent(2), Name: "United Kingdom", Kind: places.KindCountry},
		{ID: 8, ParentID: parent(7), Name: "London", Kind: places.KindCity},
		{ID: 9, ParentID: parent(20), Name: "United States", Kind: places.KindCountry},
		{ID: 10, ParentID: parent(9), Name: "New York", Kind: places.KindCity},
		{ID: 11, ParentID: parent(1), Name: "Central European Time", Kind: places.KindTimezone},
		{ID: 13, ParentID: parent(2), Name: "Netherlands", Kind: places.KindCountry},
		{ID: 14, ParentID: parent(13), Name: "Amsterdam", Kind: places.KindCity},
		{ID: 15, ParentID: parent(2), Name: "Ireland", Kind: places.KindCountry},
		{ID: 16, ParentID: parent(15), Name: "Dublin", Kind: places.KindCity},
		{ID: 20, ParentID: parent(1), Name: "North America", Kind: places.KindRegion},
		{ID: 21, ParentID: parent(1), Name: "APAC", Kind: places.KindRegion},
		{ID: 22, ParentID: parent(21), Name: "Japan", Kind: places.KindCountry},
		{ID: 23, ParentID: parent(22), Name: "Tokyo", Kind: places.KindCity},
	}, []places.Alias{
		{PlaceID: 1, Name: "worldwide"},
		{PlaceID: 1, Name: "global"},
		{PlaceID: 1, Name: "anywhere"},
		{PlaceID: 2, Name: "europe"},
		{PlaceID: 2, Name: "european union"},
		{PlaceID: 2, Name: "eu"},
		{PlaceID: 3, Name: "france"},
		{PlaceID: 4, Name: "paris"},
		{PlaceID: 5, Name: "germany"},
		{PlaceID: 6, Name: "berlin"},
		{PlaceID: 7, Name: "united kingdom"},
		{PlaceID: 7, Name: "uk"},
		{PlaceID: 8, Name: "london"},
		{PlaceID: 9, Name: "united states"},
		{PlaceID: 9, Name: "usa"},
		{PlaceID: 9, Name: "us"},
		{PlaceID: 10, Name: "new york"},
		{PlaceID: 11, Name: "central european time"},
		{PlaceID: 11, Name: "cet"},
		{PlaceID: 13, Name: "netherlands"},
		{PlaceID: 14, Name: "amsterdam"},
		{PlaceID: 15, Name: "ireland"},
		{PlaceID: 16, Name: "dublin"},
		{PlaceID: 20, Name: "north america"},
		{PlaceID: 21, Name: "apac"},
		{PlaceID: 22, Name: "japan"},
		{PlaceID: 23, Name: "tokyo"},
	})
	if err != nil {
		t.Fatalf("NewVocabulary: %v", err)
	}
	return v
}

// testProfile is a representative subset of the seeded default profile:
// the title terms match migration 0015, and the place values mirror the
// seeded graph (Paris adds France's value, Berlin adds Germany's).
func testProfile() model.SearchProfile {
	v := []model.PlaceValue{
		{PlaceID: 1, Axis: model.PlaceAxisWindow, Value: 10},
		{PlaceID: 2, Axis: model.PlaceAxisLive, Value: 20},
		{PlaceID: 2, Axis: model.PlaceAxisWindow, Value: 40},
		{PlaceID: 3, Axis: model.PlaceAxisLive, Value: 35},
		{PlaceID: 4, Axis: model.PlaceAxisLive, Value: 50},
		{PlaceID: 5, Axis: model.PlaceAxisLive, Value: -20},
		{PlaceID: 6, Axis: model.PlaceAxisLive, Value: -35},
		{PlaceID: 7, Axis: model.PlaceAxisLive, Value: -20},
		{PlaceID: 8, Axis: model.PlaceAxisLive, Value: -40},
		{PlaceID: 9, Axis: model.PlaceAxisLive, Value: -35},
		{PlaceID: 10, Axis: model.PlaceAxisLive, Value: -70},
		{PlaceID: 11, Axis: model.PlaceAxisWindow, Value: 40},
		{PlaceID: 13, Axis: model.PlaceAxisLive, Value: -15},
		{PlaceID: 14, Axis: model.PlaceAxisLive, Value: -30},
		{PlaceID: 21, Axis: model.PlaceAxisWindow, Value: 30},
	}
	return model.SearchProfile{
		ID:          1,
		Name:        "test",
		BucketScale: model.BucketScaleFive,
		Terms: []model.SearchProfileTerm{
			{Affinity: model.AffinityTitle, Bucket: model.BucketStrongPositive, Term: "platform engineer", Weight: 60, SortOrder: 0},
			{Affinity: model.AffinityTitle, Bucket: model.BucketStrongPositive, Term: "sre", Weight: 60, SortOrder: 1},
			{Affinity: model.AffinityTitle, Bucket: model.BucketMildPositive, Term: "kubernetes", Weight: 25, SortOrder: 2},
			{Affinity: model.AffinityTitle, Bucket: model.BucketMildPositive, Term: "platform", Weight: 25, SortOrder: 3},
			{Affinity: model.AffinityTitle, Bucket: model.BucketMildPositive, Term: "linux", Weight: 15, SortOrder: 4},
			{Affinity: model.AffinityTitle, Bucket: model.BucketNeutral, Term: "contract", Weight: 0, SortOrder: 5},
			{Affinity: model.AffinityTitle, Bucket: model.BucketMildNegative, Term: "manager", Weight: -20, SortOrder: 6},
			{Affinity: model.AffinityTitle, Bucket: model.BucketStrongNegative, Term: "marketing", Weight: -120, SortOrder: 7},
		},
		Places: v,
		Remote: []model.SearchProfileRemote{
			{Policy: model.RemoteFull, Accepted: true},
			{Policy: model.RemoteHybrid, Accepted: false},
			{Policy: model.RemoteOnsite, Accepted: false},
			{Policy: model.RemoteUnknown, Accepted: true},
		},
	}
}

func TestScoreTitle(t *testing.T) {
	p := testProfile()
	tests := []struct {
		name    string
		title   string
		want    int
		matches int
	}{
		{"strong and weak", "Platform Engineer", 85, 2}, // 60 + 25
		{"strong only", "SRE (F/H)", 60, 1},
		{"manager penalty", "Engineering Manager - Platform", 5, 2}, // 25 - 20
		{"strong negative clamps to zero", "Marketing Platform Lead", 0, 2},
		{"token boundary", "Wholesale Operations", 0, 0},
		{"empty", "", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ScoreTitle(tt.title, p)
			if got.Score != tt.want {
				t.Errorf("title %q score = %d, want %d (matches %v)", tt.title, got.Score, tt.want, got.Matches)
			}
			if len(got.Matches) != tt.matches {
				t.Errorf("title %q matches = %d, want %d (%v)", tt.title, len(got.Matches), tt.matches, got.Matches)
			}
		})
	}
}

func TestScoreTitleNeutralTermAppearsInReasons(t *testing.T) {
	got := ScoreTitle("Platform Engineer - Contract", testProfile())
	if got.Score != 85 {
		t.Errorf("score = %d, want 85", got.Score)
	}
	if len(got.Matches) != 3 {
		t.Fatalf("matches = %v, want the neutral term too", got.Matches)
	}
	last := got.Matches[len(got.Matches)-1]
	if last.Term != "contract" || last.Weight != 0 || last.Bucket != model.BucketNeutral {
		t.Errorf("neutral match = %+v", last)
	}
}

func TestScoreTitleReasonsCarryBucketAndWeight(t *testing.T) {
	got := ScoreTitle("Senior SRE - Kubernetes", testProfile())
	if len(got.Matches) != 2 {
		t.Fatalf("matches = %v", got.Matches)
	}
	if got.Matches[0].Term != "sre" || got.Matches[0].Weight != 60 || got.Matches[0].Bucket != model.BucketStrongPositive {
		t.Errorf("first match = %+v", got.Matches[0])
	}
	if got.Matches[1].Term != "kubernetes" || got.Matches[1].Weight != 25 || got.Matches[1].Bucket != model.BucketMildPositive {
		t.Errorf("second match = %+v", got.Matches[1])
	}
}

func TestScoreLocationAlternatives(t *testing.T) {
	p := testProfile()
	v := fixtureVocabulary(t)
	for _, tt := range []struct {
		name       string
		location   string
		wantScore  int
		wantPlace  string
		wantAxis   model.PlaceAxis
		wantValue  int
		wantPolicy model.RemotePolicy
	}{
		{"remote region", "Remote - Europe", 40, "Europe", model.PlaceAxisWindow, 40, model.RemoteFull},
		{"remote country inherits region window", "Remote - France", 40, "France", model.PlaceAxisWindow, 40, model.RemoteFull},
		{"onsite city", "Onsite - Paris", 50, "Paris", model.PlaceAxisLive, 50, model.RemoteOnsite},
		{"hybrid city", "Hybrid - Paris", 50, "Paris", model.PlaceAxisLive, 50, model.RemoteHybrid},
		{"unknown city uses live", "Paris", 50, "Paris", model.PlaceAxisLive, 50, model.RemoteUnknown},
		{"unknown region takes the better axis", "Europe", 40, "Europe", model.PlaceAxisWindow, 40, model.RemoteUnknown},
		{"unknown timezone uses window", "CET", 40, "Central European Time", model.PlaceAxisWindow, 40, model.RemoteUnknown},
		{"unknown falls back to window without live", "Tokyo", 30, "Tokyo", model.PlaceAxisWindow, 30, model.RemoteUnknown},
		{"unknown incompatible city clamps", "Berlin", 0, "Berlin", model.PlaceAxisLive, -35, model.RemoteUnknown},
		{"unmapped", "Atlantis", 0, "", "", 0, model.RemoteUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := ScoreLocation(tt.location, "", p, v)
			if got.Score != tt.wantScore {
				t.Errorf("score = %d, want %d (%+v)", got.Score, tt.wantScore, got)
			}
			if tt.wantPlace == "" {
				if got.Winner != nil {
					t.Errorf("winner = %+v, want none", got.Winner)
				}
				if len(got.Unmapped) != 1 || got.Unmapped[0] != tt.location {
					t.Errorf("unmapped = %v, want [%q]", got.Unmapped, tt.location)
				}
				return
			}
			if got.Winner == nil {
				t.Fatalf("winner missing, got %+v", got)
			}
			if got.Winner.Place != tt.wantPlace || got.Winner.Axis != tt.wantAxis ||
				got.Winner.Value != tt.wantValue || got.Winner.Policy != tt.wantPolicy {
				t.Errorf("winner = %+v, want place=%q axis=%q value=%d policy=%q",
					got.Winner, tt.wantPlace, tt.wantAxis, tt.wantValue, tt.wantPolicy)
			}
		})
	}
}

func TestScoreLocationBestAlternative(t *testing.T) {
	p := testProfile()
	v := fixtureVocabulary(t)
	got := ScoreLocation("Berlin, Germany; Remote - Europe", "", p, v)
	if got.Score != 40 {
		t.Errorf("score = %d, want 40 (%+v)", got.Score, got)
	}
	if got.Winner == nil || got.Winner.Alternative != "Remote - Europe" || got.Winner.Place != "Europe" {
		t.Fatalf("winner = %+v, want Remote - Europe", got.Winner)
	}
	if len(got.Alternatives) != 2 {
		t.Errorf("alternatives = %+v, want Berlin and Remote - Europe", got.Alternatives)
	}
	if len(got.Unmapped) != 0 {
		t.Errorf("unmapped = %v, want none", got.Unmapped)
	}
}

func TestScoreLocationProperties(t *testing.T) {
	p := testProfile()
	v := fixtureVocabulary(t)
	base := "Berlin, Germany"
	extra := []string{
		"Amsterdam, Netherlands",
		"Remote - Europe",
		"London, United Kingdom",
		"Atlantis",
		"CET",
	}
	baseScore := ScoreLocation(base, "", p, v).Score
	for _, add := range extra {
		combined := ScoreLocation(base+"; "+add, "", p, v).Score
		if combined < baseScore {
			t.Errorf("adding %q lowered score from %d to %d", add, baseScore, combined)
		}
	}
	// Duplicates and order do not matter.
	one := ScoreLocation("Berlin, Germany; Remote - Europe", "", p, v).Score
	two := ScoreLocation("Remote - Europe; Berlin, Germany", "", p, v).Score
	if one != two {
		t.Errorf("order changed score: %d vs %d", one, two)
	}
	dup := ScoreLocation("Remote - Europe; Remote - Europe", "", p, v).Score
	if single := ScoreLocation("Remote - Europe", "", p, v).Score; dup != single {
		t.Errorf("duplicate alternative changed score: %d vs %d", dup, single)
	}
	// A better alternative raises the score.
	stronger := p
	stronger.Places = []model.PlaceValue{}
	for _, value := range p.Places {
		if value.PlaceID == 1 && value.Axis == model.PlaceAxisWindow {
			continue
		}
		stronger.Places = append(stronger.Places, value)
	}
	stronger.Places = append(stronger.Places, model.PlaceValue{PlaceID: 1, Axis: model.PlaceAxisWindow, Value: 90})
	if got := ScoreLocation("Remote - Europe; Remote - worldwide", "", stronger, v).Score; got != 90 {
		t.Errorf("score with a stronger alternative = %d, want 90", got)
	}
}

func TestScoreLocationDescriptionFallback(t *testing.T) {
	p := testProfile()
	v := fixtureVocabulary(t)

	got := ScoreLocation("Israel", "Our team is in Paris, France.", p, v)
	if got.Source != "description" {
		t.Errorf("source = %q, want description", got.Source)
	}
	if got.Score != 50 || got.Winner == nil || got.Winner.Place != "Paris" {
		t.Errorf("description score = %+v, want Paris 50", got)
	}
	if len(got.Unmapped) != 1 || got.Unmapped[0] != "Israel" {
		t.Errorf("unmapped = %v, want [Israel]", got.Unmapped)
	}

	// A location that resolves a place suppresses description geography.
	got = ScoreLocation("Berlin, Germany", "Our team is in Paris, France.", p, v)
	if got.Source != "location" {
		t.Errorf("source = %q, want location", got.Source)
	}
	if got.Winner == nil || got.Winner.Place != "Berlin" {
		t.Errorf("winner = %+v, want Berlin", got.Winner)
	}
	for _, a := range got.Alternatives {
		if a.Place == "Paris" {
			t.Errorf("description place scored despite location: %+v", got.Alternatives)
		}
	}
}

func TestDescriptionPlacesDoNotAffectPolicy(t *testing.T) {
	p := testProfile()
	v := fixtureVocabulary(t)
	got := Score("Platform Engineer", "Remote - Europe", "Our Paris office is lovely.", p, v)
	if got.RemotePolicy != model.RemoteFull {
		t.Errorf("policy = %q, want remote from location", got.RemotePolicy)
	}
	if got.LocationAffinity.Winner == nil || got.LocationAffinity.Winner.Place != "Europe" {
		t.Errorf("winner = %+v, want the location's Europe", got.LocationAffinity.Winner)
	}
}

func TestScoreCombinesTheThreeSignals(t *testing.T) {
	got := Score("Platform Engineer", "Remote - France", "Fully remote in France.", testProfile(), fixtureVocabulary(t))
	if got.TitleAffinity.Score != 85 {
		t.Errorf("title affinity = %d, want 85", got.TitleAffinity.Score)
	}
	if got.LocationAffinity.Score != 40 {
		t.Errorf("location affinity = %d, want 40 (matches %v)", got.LocationAffinity.Score, got.LocationAffinity.Matches)
	}
	if got.RemotePolicy != model.RemoteFull {
		t.Errorf("policy = %q, want remote", got.RemotePolicy)
	}
}

func TestLegacyLocationAndDescriptionTermsAreIgnored(t *testing.T) {
	p := testProfile()
	v := fixtureVocabulary(t)
	legacy := p
	legacy.Terms = append([]model.SearchProfileTerm(nil), p.Terms...)
	legacy.Terms = append(legacy.Terms,
		model.SearchProfileTerm{Affinity: model.AffinityLocation, Bucket: model.BucketStrongPositive, Term: "france", Weight: 999},
		model.SearchProfileTerm{Affinity: model.AffinityDescription, Bucket: model.BucketStrongPositive, Term: "paris", Weight: 999},
	)

	got := ScoreLocation("Paris, France", "Our team is in Paris.", legacy, v)
	if got.Score != 50 {
		t.Errorf("score = %d, want the place value 50, not a legacy 999", got.Score)
	}
	if got.Winner == nil || got.Winner.Place != "Paris" {
		t.Errorf("winner = %+v, want Paris", got.Winner)
	}

	// With no place values, the legacy rows alone score nothing.
	noPlaces := legacy
	noPlaces.Places = nil
	if got := ScoreLocation("Paris, France", "", noPlaces, v); got.Score != 0 {
		t.Errorf("legacy-only score = %d, want 0", got.Score)
	}
}

func TestAffinityClamping(t *testing.T) {
	p := model.SearchProfile{
		Name:        "clamp",
		BucketScale: model.BucketScaleFive,
		Terms: []model.SearchProfileTerm{
			{Affinity: model.AffinityTitle, Bucket: model.BucketStrongPositive, Term: "one", Weight: 80},
			{Affinity: model.AffinityTitle, Bucket: model.BucketStrongPositive, Term: "two", Weight: 80},
		},
		Places: []model.PlaceValue{
			{PlaceID: 2, Axis: model.PlaceAxisWindow, Value: -100},
		},
	}
	if got := ScoreTitle("One Two", p); got.Score != 100 {
		t.Errorf("positive clamp = %d, want 100", got.Score)
	}
	if got := ScoreLocation("Remote - Europe", "", p, fixtureVocabulary(t)); got.Score != 0 {
		t.Errorf("negative clamp = %d, want 0", got.Score)
	}
}

func TestDeriveRemotePolicy(t *testing.T) {
	tests := []struct {
		name        string
		location    string
		description string
		want        model.RemotePolicy
	}{
		{"full remote location", "Remote - France", "", model.RemoteFull},
		{"fully remote description", "Paris", "Fully remote within France.", model.RemoteFull},
		{"hybrid phrase", "Hybrid - Paris", "", model.RemoteHybrid},
		{"remote and onsite in one description is hybrid", "Paris", "Remote or on-site.", model.RemoteHybrid},
		{"onsite location", "Onsite - Paris", "", model.RemoteOnsite},
		{"onsite description", "Paris", "This is an on-site role.", model.RemoteOnsite},
		{"no phrase is unknown", "Paris, France", "", model.RemoteUnknown},
		{"empty is unknown", "", "", model.RemoteUnknown},
		{"a remote alternative beats an onsite one", "Remote - Europe; Onsite - Berlin", "", model.RemoteFull},
		{"a remote alternative beats a hybrid one", "Remote - Europe; Hybrid - Berlin", "", model.RemoteFull},
		{"a hybrid alternative beats an onsite one", "Hybrid - Europe; Onsite - Berlin", "", model.RemoteHybrid},
		{"semicolon alternatives are independent", "Remote; Onsite", "", model.RemoteFull},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DeriveRemotePolicy(tt.location, tt.description); got != tt.want {
				t.Errorf("policy(%q, %q) = %q, want %q", tt.location, tt.description, got, tt.want)
			}
		})
	}
}

func TestRemoteAcceptedIsMembership(t *testing.T) {
	p := testProfile()
	if !RemoteAccepted(model.RemoteFull, p) || !RemoteAccepted(model.RemoteUnknown, p) {
		t.Error("profile must accept remote and unknown")
	}
	if RemoteAccepted(model.RemoteHybrid, p) || RemoteAccepted(model.RemoteOnsite, p) {
		t.Error("profile must not accept hybrid or onsite")
	}
	strict := p
	strict.Remote = []model.SearchProfileRemote{{Policy: model.RemoteFull, Accepted: true}}
	if RemoteAccepted(model.RemoteUnknown, strict) {
		t.Error("a policy without an accepted row must not be accepted")
	}
}

// TestGoldenOffer4628 pins the reported offer with the seeded Europe
// window value (15, not the illustrative 40): seven alternatives, the
// remote Europe one wins on the window axis, and the unmapped segments are
// reported rather than silently dropped.
func TestGoldenOffer4628(t *testing.T) {
	location := "Amsterdam, Netherlands; Berlin, Germany; Germany; Israel; London, United Kingdom; Prague, Czech Republic; Remote - Europe; United Kingdom"
	p := testProfile()
	for i := range p.Places {
		if p.Places[i].PlaceID == 2 && p.Places[i].Axis == model.PlaceAxisWindow {
			p.Places[i].Value = 15
		}
	}
	got := Score("Senior Site Reliability Engineer (SRE)", location, "", p, fixtureVocabulary(t))
	if got.RemotePolicy != model.RemoteFull {
		t.Errorf("policy = %q, want remote", got.RemotePolicy)
	}
	la := got.LocationAffinity
	if la.Score != 15 {
		t.Errorf("location affinity = %d, want 15", la.Score)
	}
	if la.Winner == nil || la.Winner.Alternative != "Remote - Europe" ||
		la.Winner.Place != "Europe" || la.Winner.Axis != model.PlaceAxisWindow || la.Winner.Value != 15 {
		t.Errorf("winner = %+v, want Remote - Europe on window 15", la.Winner)
	}
	wantUnmapped := map[string]bool{"Israel": true, "Prague, Czech Republic": true}
	if len(la.Unmapped) != len(wantUnmapped) {
		t.Errorf("unmapped = %v, want %v", la.Unmapped, wantUnmapped)
	}
	for _, u := range la.Unmapped {
		if !wantUnmapped[u] {
			t.Errorf("unexpected unmapped %q", u)
		}
	}
}

// TestGoldenOffer4620 pins a single London alternative: it resolves
// London, uses the live axis because the alternative states no remote
// policy, and the negative value clamps to zero.
func TestGoldenOffer4620(t *testing.T) {
	got := Score("Senior Product Manager, Search Infrastructure", "London, United Kingdom",
		"This is a hybrid role, three days in the office.", testProfile(), fixtureVocabulary(t))
	if got.RemotePolicy != model.RemoteHybrid {
		t.Errorf("policy = %q, want hybrid from the description", got.RemotePolicy)
	}
	la := got.LocationAffinity
	if la.Score != 0 {
		t.Errorf("location affinity = %d, want 0", la.Score)
	}
	if la.Winner == nil || la.Winner.Alternative != "London, United Kingdom" ||
		la.Winner.Place != "London" || la.Winner.Axis != model.PlaceAxisLive || la.Winner.Value != -40 {
		t.Errorf("winner = %+v, want London live -40", la.Winner)
	}
}

// TestGoldenAnywhereInTheWorld pins the common unrestricted location:
// it resolves to the globe on the window axis at the seeded value.
func TestGoldenAnywhereInTheWorld(t *testing.T) {
	got := Score("Site Reliability Engineer", "anywhere in the world", "", testProfile(), fixtureVocabulary(t))
	la := got.LocationAffinity
	if la.Score != 10 {
		t.Errorf("location affinity = %d, want 10", la.Score)
	}
	if la.Winner == nil || la.Winner.Place != "Globe" ||
		la.Winner.Axis != model.PlaceAxisWindow || la.Winner.Value != 10 {
		t.Errorf("winner = %+v, want Globe on window 10", la.Winner)
	}
}

func TestScoreDoesNotUseStoredScores(t *testing.T) {
	p := testProfile()
	titled := ScoreTitle("Platform Engineer", p)
	if titled.Score != 85 {
		t.Fatalf("score = %d", titled.Score)
	}
	// A different profile computes a different score from the same title.
	p.Terms = []model.SearchProfileTerm{
		{Affinity: model.AffinityTitle, Bucket: model.BucketStrongNegative, Term: "platform engineer", Weight: -60},
	}
	if got := ScoreTitle("Platform Engineer", p); got.Score != 0 {
		t.Errorf("score with changed profile = %d, want 0", got.Score)
	}
}

func TestScoreLocationNilVocabulary(t *testing.T) {
	got := ScoreLocation("Paris, France", "Paris", testProfile(), nil)
	if got.Score != 0 || got.Winner != nil {
		t.Errorf("nil vocabulary result = %+v, want nothing scored", got)
	}
}

func TestLocationAffinityMatchesAreStable(t *testing.T) {
	// The flat compatibility list names resolved places with their raw
	// contribution and follows alternative order.
	got := ScoreLocation("Berlin, Germany; Remote - Europe", "", testProfile(), fixtureVocabulary(t))
	want := []Match{{Term: "Berlin", Weight: -35}, {Term: "Europe", Weight: 40}}
	if !reflect.DeepEqual(got.Matches, want) {
		t.Errorf("Matches = %+v, want %+v", got.Matches, want)
	}
}
