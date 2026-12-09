// Package places owns JobWatch's place vocabulary: the single-parent
// hierarchy of globe, regions, countries, cities and timezones, the
// aliases that location text is matched against, and the lookup of the
// per-profile absolute values on the live and window axes.
//
// The package is pure once a vocabulary is loaded. It never touches the
// database while resolving text or looking up a value; Load and
// LoadValues are the only I/O entry points.
package places

import (
	"fmt"
	"sort"
	"strings"

	"github.com/stepbeta/jobwatch/internal/model"
)

// Kind is the place kind. It gates which value axes a place may carry.
type Kind string

const (
	KindGlobe    Kind = "globe"
	KindRegion   Kind = "region"
	KindCountry  Kind = "country"
	KindCity     Kind = "city"
	KindTimezone Kind = "timezone"
)

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool {
	switch k {
	case KindGlobe, KindRegion, KindCountry, KindCity, KindTimezone:
		return true
	}
	return false
}

// Axis is the value axis a place contribution is read from.
type Axis = model.PlaceAxis

const (
	// AxisLive answers "would I be based there"; onsite and hybrid
	// alternatives use it.
	AxisLive = model.PlaceAxisLive
	// AxisWindow answers "can I work from there"; remote alternatives
	// use it.
	AxisWindow = model.PlaceAxisWindow
)

// Axes returns the value axes a place of kind k may carry. Regions may
// carry both; cities and countries carry live only; timezones and the
// globe carry window only.
func (k Kind) Axes() []Axis {
	switch k {
	case KindRegion:
		return []Axis{AxisLive, AxisWindow}
	case KindCountry, KindCity:
		return []Axis{AxisLive}
	case KindTimezone, KindGlobe:
		return []Axis{AxisWindow}
	}
	return nil
}

// Allows reports whether a place of kind k may carry a value on axis.
func (k Kind) Allows(axis Axis) bool {
	for _, a := range k.Axes() {
		if a == axis {
			return true
		}
	}
	return false
}

// Place is one node of the hierarchy. ParentID is nil only for the root.
type Place struct {
	ID        int64
	ParentID  *int64
	Name      string
	Kind      Kind
	SortOrder int
}

// Alias maps normalized location text to a place. Name is the text as
// entered; the vocabulary normalizes it with model.NormalizeKeywords.
type Alias struct {
	PlaceID int64
	Name    string
}

// Vocabulary is an immutable place graph with alias matching indexes.
type Vocabulary struct {
	byID       map[int64]Place
	children   map[int64][]Place
	aliasOwner map[string]int64
	aliasNames map[int64][]string
	depths     map[int64]int
	rootID     int64
	maxSpan    int
}

// NewVocabulary builds a vocabulary from places and aliases. It rejects
// invalid input instead of repairing it: a duplicate place ID with a
// different parent (a second parent), a missing parent, a cycle, more
// than one root, a root that is not the globe, a place with no alias, an
// alias pointing at an unknown place, an empty alias and a normalized
// alias claimed twice.
func NewVocabulary(ps []Place, as []Alias) (*Vocabulary, error) {
	byID := make(map[int64]Place, len(ps))
	for _, p := range ps {
		if p.ID <= 0 {
			return nil, fmt.Errorf("place id %d is not positive", p.ID)
		}
		if prev, dup := byID[p.ID]; dup {
			if !sameParent(prev.ParentID, p.ParentID) {
				return nil, fmt.Errorf("place %d has more than one parent", p.ID)
			}
			return nil, fmt.Errorf("place %d is defined twice", p.ID)
		}
		if strings.TrimSpace(p.Name) == "" {
			return nil, fmt.Errorf("place %d has no name", p.ID)
		}
		if !p.Kind.Valid() {
			return nil, fmt.Errorf("place %d has unknown kind %q", p.ID, p.Kind)
		}
		byID[p.ID] = p
	}
	if len(byID) == 0 {
		return nil, fmt.Errorf("place vocabulary is empty")
	}

	var rootID int64
	for id, p := range byID {
		if p.ParentID == nil {
			if rootID != 0 {
				return nil, fmt.Errorf("places %d and %d are both roots", rootID, id)
			}
			rootID = id
			continue
		}
		if p.Kind == KindGlobe {
			return nil, fmt.Errorf("globe place %d has a parent", id)
		}
		if *p.ParentID == id {
			return nil, fmt.Errorf("place %d is its own parent", id)
		}
		if _, ok := byID[*p.ParentID]; !ok {
			return nil, fmt.Errorf("place %d references missing parent %d", id, *p.ParentID)
		}
	}
	if rootID == 0 {
		return nil, fmt.Errorf("place vocabulary has no root")
	}
	if byID[rootID].Kind != KindGlobe {
		return nil, fmt.Errorf("root place %d is %q, want globe", rootID, byID[rootID].Kind)
	}

	children := make(map[int64][]Place, len(byID))
	for _, p := range byID {
		if p.ParentID != nil {
			children[*p.ParentID] = append(children[*p.ParentID], p)
		}
	}
	for parent := range children {
		sort.Slice(children[parent], func(i, j int) bool {
			a, b := children[parent][i], children[parent][j]
			if a.SortOrder != b.SortOrder {
				return a.SortOrder < b.SortOrder
			}
			if a.Name != b.Name {
				return a.Name < b.Name
			}
			return a.ID < b.ID
		})
	}

	depths, err := computeDepths(byID, rootID)
	if err != nil {
		return nil, err
	}

	aliasOwner := make(map[string]int64, len(as))
	aliasNames := make(map[int64][]string, len(as))
	covered := make(map[int64]bool, len(as))
	maxSpan := 1
	for _, a := range as {
		if _, ok := byID[a.PlaceID]; !ok {
			return nil, fmt.Errorf("alias %q references unknown place %d", a.Name, a.PlaceID)
		}
		normalized := model.NormalizeKeywords(a.Name)
		if normalized == "" {
			return nil, fmt.Errorf("alias for place %d is empty after normalization", a.PlaceID)
		}
		if owner, dup := aliasOwner[normalized]; dup {
			return nil, fmt.Errorf("alias %q is already owned by place %d", normalized, owner)
		}
		aliasOwner[normalized] = a.PlaceID
		aliasNames[a.PlaceID] = append(aliasNames[a.PlaceID], strings.TrimSpace(a.Name))
		covered[a.PlaceID] = true
		if span := len(strings.Fields(normalized)); span > maxSpan {
			maxSpan = span
		}
	}
	for id := range byID {
		if !covered[id] {
			return nil, fmt.Errorf("place %d has no alias", id)
		}
	}
	for id := range aliasNames {
		sort.Strings(aliasNames[id])
	}

	return &Vocabulary{
		byID:       byID,
		children:   children,
		aliasOwner: aliasOwner,
		aliasNames: aliasNames,
		depths:     depths,
		rootID:     rootID,
		maxSpan:    maxSpan,
	}, nil
}

func sameParent(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// computeDepths walks every parent chain once. It returns an error if a
// chain revisits a place (a cycle).
func computeDepths(byID map[int64]Place, rootID int64) (map[int64]int, error) {
	depths := make(map[int64]int, len(byID))
	var chain []int64
	for id := range byID {
		if _, done := depths[id]; done {
			continue
		}
		chain = chain[:0]
		path := make(map[int64]bool, 8)
		cur := id
		base := 0
		for {
			if depth, ok := depths[cur]; ok {
				base = depth
				break
			}
			if path[cur] {
				return nil, fmt.Errorf("cycle in place hierarchy at place %d", cur)
			}
			path[cur] = true
			chain = append(chain, cur)
			parent := byID[cur].ParentID
			if parent == nil {
				base = -1
				break
			}
			cur = *parent
		}
		for i := len(chain) - 1; i >= 0; i-- {
			base++
			depths[chain[i]] = base
		}
	}
	return depths, nil
}

// Root returns the globe root.
func (v *Vocabulary) Root() Place {
	return v.byID[v.rootID]
}

// Len returns the number of places.
func (v *Vocabulary) Len() int {
	return len(v.byID)
}

// PlaceByID returns the place with id.
func (v *Vocabulary) PlaceByID(id int64) (Place, bool) {
	p, ok := v.byID[id]
	return p, ok
}

// Children returns the direct children of id in tree order. A place with
// no children returns nil.
func (v *Vocabulary) Children(id int64) []Place {
	kids := v.children[id]
	if len(kids) == 0 {
		return nil
	}
	out := make([]Place, len(kids))
	copy(out, kids)
	return out
}

// Aliases returns the aliases of id in display order. An unknown place
// returns nil.
func (v *Vocabulary) Aliases(id int64) []string {
	names := v.aliasNames[id]
	if len(names) == 0 {
		return nil
	}
	out := make([]string, len(names))
	copy(out, names)
	return out
}

// Depth returns the distance from the root: the root is 0, its children
// are 1, and so on.
func (v *Vocabulary) Depth(id int64) int {
	return v.depths[id]
}

// Places returns every place ordered by depth, then tree order. It is
// intended for rendering the whole hierarchy.
func (v *Vocabulary) Places() []Place {
	out := make([]Place, 0, len(v.byID))
	for id := range v.byID {
		out = append(out, v.byID[id])
	}
	sort.Slice(out, func(i, j int) bool {
		if v.depths[out[i].ID] != v.depths[out[j].ID] {
			return v.depths[out[i].ID] < v.depths[out[j].ID]
		}
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}
