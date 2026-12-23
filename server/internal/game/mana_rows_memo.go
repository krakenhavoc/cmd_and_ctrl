package game

import "sync"

// mana_rows_memo.go — a permanent's merged mana rows without a new list
// per ask (#7234, #3615 perf7/perf8).
//
// manaAbilitiesOf (the planner's and the payment search's read, no
// origins) asks every land and mana source for its rows once per gate,
// per view and per costed search. When the rows are merged — an own
// row plus a land type's, or anything plus a layer-6 grant such as
// Chromatic Lantern's "{T}: Add one mana of any color" — every ask
// built the list again: on the wide table about 11% of all the bytes a
// game allocates.
//
// The merged list is a pure function of the three slices it is built
// from: the declared rows, the intrinsic land-type rows and each grant's
// catalog rows, in order. Every one of those is a shared read-only
// slice (a catalog definition's ManaAbilities, intrinsicLandRows or
// sharedIntrinsicRows), so the memo is keyed on their IDENTITY — the
// backing array and the length — not on their text. A test that swaps
// the catalog builds new definitions with new slices and simply misses;
// a key holds its slices, so an address cannot be reused while it is
// kept. The answer is the same rows, element for element; only who
// allocated them changes. The returned slice is capacity-clipped and
// read-only, as the catalog's own rows always were.

// mergedManaGrantSlots is how many granted row lists a key can hold. A
// permanent with more non-empty grants than this is merged as before.
const mergedManaGrantSlots = 4

// mergedManaRowsLimit bounds the memo. The distinct (definition, land
// types, grant set) triples a process sees are few; reaching the bound
// clears the memo rather than evicting, because a rebuild is cheap and
// correct. A var for the test that crosses it.
var mergedManaRowsLimit = 1024

// manaRowsID is one slice's identity: its first element and its length.
type manaRowsID struct {
	p *ManaAbilityShape
	n int
}

func manaRowsIDOf(rows []ManaAbilityShape) manaRowsID {
	if len(rows) == 0 {
		return manaRowsID{}
	}
	return manaRowsID{p: &rows[0], n: len(rows)}
}

// mergedManaKey is the identity of everything a merged list is built
// from. Comparable, so it is the map key itself.
type mergedManaKey struct {
	declared  manaRowsID
	intrinsic manaRowsID
	grants    [mergedManaGrantSlots]manaRowsID
}

// mergedManaKeyOf builds the key, or reports false when the rows cannot
// be keyed: more non-empty grants than the key holds. It reads each
// grant's rows from the catalog exactly as the merge does.
func mergedManaKeyOf(declared, intrinsic []ManaAbilityShape, grants []GrantedAbility) (mergedManaKey, bool) {
	k := mergedManaKey{declared: manaRowsIDOf(declared), intrinsic: manaRowsIDOf(intrinsic)}
	n := 0
	for _, gr := range grants {
		abs := CatalogManaAbilities(gr.Key)
		if len(abs) == 0 {
			continue
		}
		if n == mergedManaGrantSlots {
			return mergedManaKey{}, false
		}
		k.grants[n] = manaRowsIDOf(abs)
		n++
	}
	return k, true
}

// mergedManaRows is the memo. Process-wide and behind its own lock:
// rows are read under many games' read locks at once. A kept slice is
// never written after it is stored.
var mergedManaRows struct {
	mu sync.RWMutex
	m  map[mergedManaKey][]ManaAbilityShape
}

func (k mergedManaKey) get() ([]ManaAbilityShape, bool) {
	mergedManaRows.mu.RLock()
	rows, ok := mergedManaRows.m[k]
	mergedManaRows.mu.RUnlock()
	return rows, ok
}

// put keeps rows, clipped so an append by a reader cannot reach them.
func (k mergedManaKey) put(rows []ManaAbilityShape) []ManaAbilityShape {
	rows = rows[:len(rows):len(rows)]
	mergedManaRows.mu.Lock()
	if mergedManaRows.m == nil || len(mergedManaRows.m) >= mergedManaRowsLimit {
		mergedManaRows.m = make(map[mergedManaKey][]ManaAbilityShape, 64)
	}
	mergedManaRows.m[k] = rows
	mergedManaRows.mu.Unlock()
	return rows
}

func resetMergedManaRows() {
	mergedManaRows.mu.Lock()
	mergedManaRows.m = nil
	mergedManaRows.mu.Unlock()
}

// sharedIntrinsicRows holds a multi-type land's intrinsic rows by the
// order its subtypes name the types (intrinsicOrderCode), so a Plains
// Forest answers with the same read-only slice every time, as a
// one-type land does with intrinsicLandRows. At most 325 orders exist
// (the ordered choices of 2 to 5 of the 5 types), so it is never
// bounded.
var sharedIntrinsicRows struct {
	mu sync.RWMutex
	m  map[uint16][]ManaAbilityShape
}

// intrinsicRowsFor answers the rows for an order code, building them
// once. order lists landTypeMana indices in subtype order.
func intrinsicRowsFor(code uint16, order []uint8) []ManaAbilityShape {
	sharedIntrinsicRows.mu.RLock()
	rows, ok := sharedIntrinsicRows.m[code]
	sharedIntrinsicRows.mu.RUnlock()
	if ok {
		return rows
	}
	rows = make([]ManaAbilityShape, 0, len(order))
	for _, i := range order {
		lt := landTypeMana[i]
		rows = append(rows, ManaAbilityShape{
			TapCost:  true,
			Produced: lt.Produced,
			Label:    lt.Label,
		})
	}
	sharedIntrinsicRows.mu.Lock()
	if prev, ok := sharedIntrinsicRows.m[code]; ok {
		rows = prev
	} else {
		if sharedIntrinsicRows.m == nil {
			sharedIntrinsicRows.m = make(map[uint16][]ManaAbilityShape, 16)
		}
		sharedIntrinsicRows.m[code] = rows
	}
	sharedIntrinsicRows.mu.Unlock()
	return rows
}
