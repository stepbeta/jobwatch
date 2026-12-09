package places

import (
	"strings"

	"github.com/stepbeta/jobwatch/internal/model"
)

// Resolve matches one location segment against the vocabulary and returns
// the single place it names. Matching is whole-token after
// model.NormalizeKeywords. When one matched place is an ancestor of
// another, the deeper place wins, so "London, United Kingdom" resolves to
// London alone; otherwise the longest alias span wins and ties go to the
// deeper place. It returns false when the segment names no place.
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
			switch {
			case bestSpan == 0:
				bestID, bestSpan, bestDepth = id, span, depth
			case v.isAncestor(bestID, id):
				// The new place refines the current best.
				bestID, bestSpan, bestDepth = id, span, depth
			case v.isAncestor(id, bestID):
				// The new place is an ancestor of a better match.
			case span > bestSpan || (span == bestSpan && depth > bestDepth):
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

// isAncestor reports whether ancestor is on the parent chain of place.
func (v *Vocabulary) isAncestor(ancestor, place int64) bool {
	cur := place
	for {
		p, ok := v.byID[cur]
		if !ok || p.ParentID == nil {
			return false
		}
		cur = *p.ParentID
		if cur == ancestor {
			return true
		}
	}
}
