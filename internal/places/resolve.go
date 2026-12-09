package places

import (
	"strings"

	"github.com/stepbeta/jobwatch/internal/model"
)

// Resolve matches one location segment against the vocabulary and returns
// the single place it names. Matching is whole-token after
// model.NormalizeKeywords. The longest alias span wins; when spans tie,
// the deeper place wins, so "Berlin, Germany" resolves to Berlin alone.
// It returns false when the segment names no place.
func (v *Vocabulary) Resolve(segment string) (Place, bool) {
	tokens := strings.Fields(model.NormalizeKeywords(segment))
	var bestID int64
	bestSpan, bestDepth := 0, -1
	for start := 0; start < len(tokens); start++ {
		maxSpan := v.maxSpan
		if remaining := len(tokens) - start; maxSpan > remaining {
			maxSpan = remaining
		}
		for span := maxSpan; span >= 1; span-- {
			phrase := strings.Join(tokens[start:start+span], " ")
			id, ok := v.aliasOwner[phrase]
			if !ok {
				continue
			}
			depth := v.depths[id]
			if bestSpan == 0 || span > bestSpan || (span == bestSpan && depth > bestDepth) {
				bestID, bestSpan, bestDepth = id, span, depth
			}
			// A shorter phrase at this starting token cannot beat the one
			// just found; a phrase starting later can still win on span.
			break
		}
	}
	if bestSpan == 0 {
		return Place{}, false
	}
	return v.byID[bestID], true
}
