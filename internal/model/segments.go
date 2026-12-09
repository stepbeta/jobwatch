package model

import "strings"

// hyphenSeparator is the sentinel used while splitting the " - " sequence.
// NUL never appears in real location text.
const hyphenSeparator = "\x00"

// segment is one location alternative. sep is the separator that preceded
// it: empty for the first segment, otherwise one of ",", ";", "·", "|",
// "/", "(", ")" or " - ".
type segment struct {
	text string
	sep  string
}

// SplitLocation splits free-text location into ordered alternatives on
// `;`, `,`, `·`, `|`, `/`, parentheses and the `" - "` sequence. It
// preserves the original case, accents and any other punctuation, trims
// each segment and drops empty segments. A segment without a separator
// is returned whole.
func SplitLocation(location string) []string {
	segs := splitLocation(location)
	if len(segs) == 0 {
		return nil
	}
	out := make([]string, len(segs))
	for i, seg := range segs {
		out[i] = seg.text
	}
	return out
}

// SplitAlternatives splits free-text location into top-level alternatives.
// Alternatives are separated by `;`, `·`, `|`, `/` and parentheses; a
// comma and the `" - "` sequence stay inside an alternative, so a place
// qualifier (`Paris, France`, `Remote - Europe`) remains one alternative.
// It preserves case and accents, trims each segment and drops empty
// segments.
func SplitAlternatives(location string) []string {
	segs := strings.FieldsFunc(location, func(r rune) bool {
		switch r {
		case ';', '·', '|', '/', '(', ')':
			return true
		}
		return false
	})
	out := make([]string, 0, len(segs))
	for _, seg := range segs {
		if text := strings.TrimSpace(seg); text != "" {
			out = append(out, text)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// splitLocation is SplitLocation plus the separator before each segment,
// needed by LocationBucket to keep its historical single-segment output
// when a middle dot appears: before the shared grammar, `·` was ordinary
// punctuation inside one segment, not a separator.
func splitLocation(location string) []segment {
	s := strings.ReplaceAll(location, " - ", hyphenSeparator)
	var out []segment
	var current []rune
	pendingSep := ""
	flush := func() {
		if text := strings.TrimSpace(string(current)); text != "" {
			out = append(out, segment{text: text, sep: pendingSep})
		}
		current = current[:0]
	}
	for _, r := range s {
		switch r {
		case ',', ';', '·', '|', '/', '(', ')', '\x00':
			flush()
			pendingSep = string(r)
		default:
			current = append(current, r)
		}
	}
	flush()
	return out
}
