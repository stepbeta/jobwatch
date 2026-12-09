// Package classify is JobWatch's deterministic scoring engine. It turns
// offer facts (title, location, description) into title affinity,
// location affinity and a remote policy, using a user search profile and
// the shared place vocabulary. There is no LLM and no I/O: the same input
// and profile always produce the same output.
//
// Title terms are stored per profile in search_profile_terms. Location
// affinity is computed from the profile's absolute place values on the
// live and window axes: each location alternative is resolved to one
// place, scored on the axis its own policy selects, and the best
// alternative wins. Description geography is used only when the location
// resolves no place. Legacy location and description term rows are
// ignored. The remote phrase lists are fixed; the user selects which
// derived policies are acceptable.
package classify

import (
	"strings"

	"github.com/stepbeta/jobwatch/internal/model"
	"github.com/stepbeta/jobwatch/internal/places"
)

// Match is one profile term that matched an offer text. Neutral terms are
// reported with weight 0: they explain a match without changing the score.
type Match struct {
	Term   string
	Weight int
	Bucket model.TermBucket
}

// Affinity is a computed score (0..100) plus the terms that produced it.
type Affinity struct {
	Score   int
	Matches []Match
}

// LocationMatch is the evidence for one location alternative that
// resolved a place. Alternative is the text as written, Value the raw
// contribution before the final clamp.
type LocationMatch struct {
	Alternative string
	Place       string
	Axis        model.PlaceAxis
	Value       int
	Policy      model.RemotePolicy
}

// LocationAffinity is the read-time location score and its explanation.
// Winner is the best alternative; Alternatives lists every resolved
// alternative; Unmapped lists location alternatives that resolved no
// place. Source is "location", "description", or empty when nothing was
// scored. Matches is a flat compatibility view of the resolved places.
type LocationAffinity struct {
	Score        int
	Matches      []Match
	Winner       *LocationMatch
	Alternatives []LocationMatch
	Unmapped     []string
	Source       string
}

// Result is the read-time classification of one offer against one
// profile.
type Result struct {
	TitleAffinity    Affinity
	LocationAffinity LocationAffinity
	RemotePolicy     model.RemotePolicy
}

// Score computes the three signals for one offer. location and
// description may be empty; the description contributes to location
// affinity only when the location resolves no place, and never to the
// place values or the axis selection. vocab is the shared place graph;
// a nil vocabulary scores no location affinity.
func Score(title, location, description string, p model.SearchProfile, vocab *places.Vocabulary) Result {
	return Result{
		TitleAffinity:    ScoreTitle(title, p),
		LocationAffinity: ScoreLocation(location, description, p, vocab),
		RemotePolicy:     DeriveRemotePolicy(location, description),
	}
}

// ScoreTitle adds the weights of the profile's title terms that match the
// title, using whole-token phrase matching after model.NormalizeTitle.
func ScoreTitle(title string, p model.SearchProfile) Affinity {
	norm := model.NormalizeTitle(title)
	matches := make([]Match, 0, 4)
	for _, t := range p.Terms {
		if t.Affinity != model.AffinityTitle {
			continue
		}
		if containsPhrase(norm, t.Term) {
			matches = append(matches, Match{Term: t.Term, Weight: t.Weight, Bucket: t.Bucket})
		}
	}
	return newAffinity(matches)
}

// ScoreLocation scores each location alternative independently and
// returns the best one, clamped to 0..100. Each alternative resolves to
// exactly one place. A remote alternative reads the window axis, an
// onsite or hybrid one reads live, and an unknown one takes the better
// axis its place kind allows. Description geography is scored with the
// same place model only when no location alternative resolved a place;
// it never changes the remote policy.
func ScoreLocation(location, description string, p model.SearchProfile, vocab *places.Vocabulary) LocationAffinity {
	if vocab == nil {
		return LocationAffinity{Source: ""}
	}
	values, err := places.NewValues(p.Places)
	if err != nil {
		values = places.Values{}
	}
	out := scoreAlternatives(model.SplitAlternatives(location), values, vocab, "location")
	if len(out.Alternatives) > 0 {
		return out
	}
	desc := scoreAlternatives(model.SplitLocation(description), values, vocab, "description")
	if len(desc.Alternatives) > 0 {
		desc.Unmapped = out.Unmapped
		return desc
	}
	return out
}

// scoreAlternatives resolves and scores a list of alternatives. The
// winner is the highest raw value; ties keep the earlier alternative.
func scoreAlternatives(alternatives []string, values places.Values, vocab *places.Vocabulary, source string) LocationAffinity {
	out := LocationAffinity{
		Matches:      []Match{},
		Alternatives: []LocationMatch{},
		Source:       "",
	}
	for _, alternative := range alternatives {
		place, ok := vocab.Resolve(alternative)
		if !ok {
			if source == "location" {
				out.Unmapped = append(out.Unmapped, alternative)
			}
			continue
		}
		policy := model.RemoteUnknown
		if source == "location" {
			policy = detectPolicy(alternative)
		}
		axis, value, _ := contribution(vocab, values, place, policy)
		out.Alternatives = append(out.Alternatives, LocationMatch{
			Alternative: alternative,
			Place:       place.Name,
			Axis:        axis,
			Value:       value,
			Policy:      policy,
		})
		out.Matches = append(out.Matches, Match{Term: place.Name, Weight: value})
	}
	if len(out.Alternatives) == 0 {
		return out
	}
	out.Source = source
	best := out.Alternatives[0]
	for _, m := range out.Alternatives[1:] {
		if m.Value > best.Value {
			best = m
		}
	}
	out.Winner = &best
	out.Score = clamp(best.Value)
	return out
}

// contribution reads the place value on the axis selected by policy. An
// unknown policy considers only the axes the place kind allows and takes
// the higher value, so a city never borrows a region's window value.
func contribution(vocab *places.Vocabulary, values places.Values, place places.Place, policy model.RemotePolicy) (model.PlaceAxis, int, bool) {
	switch policy {
	case model.RemoteFull:
		value, ok := vocab.Value(values, place.ID, places.AxisWindow)
		return model.PlaceAxisWindow, value, ok
	case model.RemoteHybrid, model.RemoteOnsite:
		value, ok := vocab.Value(values, place.ID, places.AxisLive)
		return model.PlaceAxisLive, value, ok
	default:
		// Prefer the axes the place kind allows. If none of them has a
		// value, fall back to the other axis: an unknown alternative with
		// no live value still uses the place's window value.
		var bestAxis model.PlaceAxis
		best, found := 0, false
		for _, axis := range place.Kind.Axes() {
			value, ok := vocab.Value(values, place.ID, axis)
			if !ok {
				continue
			}
			if !found || value > best {
				bestAxis, best, found = axis, value, true
			}
		}
		if found {
			return bestAxis, best, true
		}
		for _, axis := range []model.PlaceAxis{model.PlaceAxisWindow, model.PlaceAxisLive} {
			if value, ok := vocab.Value(values, place.ID, axis); ok {
				return axis, value, true
			}
		}
		return "", 0, false
	}
}

// DeriveRemotePolicy is the fixed detector: it produces the offer fact
// from the location and description text. Each location alternative is
// detected on its own and the most permissive policy wins, so remote in
// one alternative and onsite in another do not combine into hybrid. The
// description is detected as one text, exactly as before. The user cannot
// edit the phrase lists; only the acceptance of the result is a
// preference.
func DeriveRemotePolicy(location, description string) model.RemotePolicy {
	best := model.RemoteUnknown
	for _, alternative := range model.SplitAlternatives(location) {
		best = morePermissive(best, detectPolicy(alternative))
	}
	best = morePermissive(best, detectPolicy(description))
	return best
}

// policyRank orders policies from most to least permissive.
func policyRank(p model.RemotePolicy) int {
	switch p {
	case model.RemoteFull:
		return 3
	case model.RemoteHybrid:
		return 2
	case model.RemoteOnsite:
		return 1
	default:
		return 0
	}
}

func morePermissive(a, b model.RemotePolicy) model.RemotePolicy {
	if policyRank(b) > policyRank(a) {
		return b
	}
	return a
}

// detectPolicy applies the fixed phrase lists to one text. Remote and
// onsite phrases in the same text make it hybrid.
func detectPolicy(text string) model.RemotePolicy {
	norm := model.NormalizeKeywords(text)
	remote := matchAny(norm, remotePhrases) != ""
	hybrid := matchAny(norm, hybridPhrases) != ""
	onsite := matchAny(norm, onsitePhrases) != ""

	switch {
	case hybrid || (remote && onsite):
		return model.RemoteHybrid
	case onsite:
		return model.RemoteOnsite
	case remote:
		return model.RemoteFull
	default:
		return model.RemoteUnknown
	}
}

// RemoteAccepted reports whether the profile accepts a derived policy. It
// is a membership check, never a weighted score.
func RemoteAccepted(policy model.RemotePolicy, p model.SearchProfile) bool {
	return p.Accepts(policy)
}

func clamp(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}

// newAffinity sums the matched weights and clamps the total to 0..100.
func newAffinity(matches []Match) Affinity {
	score := 0
	for _, m := range matches {
		score += m.Weight
	}
	return Affinity{Score: clamp(score), Matches: matches}
}

// containsPhrase reports whether the normalized phrase occurs in the
// normalized text as a whole token sequence. Both strings must already be
// normalized with model.NormalizeTitle or model.NormalizeKeywords.
func containsPhrase(normalized, phrase string) bool {
	p := model.NormalizeKeywords(phrase)
	if p == "" {
		return false
	}
	return strings.Contains(" "+normalized+" ", " "+p+" ")
}

// matchAny returns the first phrase contained in normalized text, or "".
func matchAny(normalized string, phrases []string) string {
	for _, p := range phrases {
		if containsPhrase(normalized, p) {
			return p
		}
	}
	return ""
}
