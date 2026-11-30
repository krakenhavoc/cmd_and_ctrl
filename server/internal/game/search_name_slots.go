package game

// search_name_slots.go — a library search whose picks are limited by a
// multiset of names (#5458): "For each creature you control, you may
// search your library for a creature card with the same name as that
// creature" (Doubling Chant), "Choose five permanents you control. For
// each of those permanents, you may search your library for a card with
// the same name as that permanent" (Clarion Ultimatum).
//
// Each named permanent is a SLOT: the names it has (CR 201.2a: two objects
// have the same name if they have at least one name in common, so a slot
// may hold two). A picked set is legal when its cards can be given to
// distinct slots, each card to a slot it shares a name with: two Grizzly
// Bears on the battlefield allow two Grizzly Bears from the library, one
// allows one. It is a bipartite matching, decided by augmenting paths.
//
// The slots ride the search's set rule as data (SearchRule.slots,
// snapshotted as ruleNameSlots), and the rule's key is one an older binary
// does not know, so it refuses such a restore point rather than accept an
// unlimited pick.

// searchNameSlotsRule is the registered key the slots ride. The function
// accepts everything; setAllows checks the slots, which the function
// cannot see. An on-disk key: never renamed, never reused.
var searchNameSlotsRule = RegisterSearchRule("engine/search-name-slots", func([]Card, int) bool { return true })

// SearchRuleSameNameAsEach is the set rule for "for each of those
// permanents, a card with the same name as that permanent": `slots` holds
// each permanent's names (NamesOf, read as the effect resolves). A
// permanent with no name is no slot (CR 201.2a: it has the same name as
// nothing).
func SearchRuleSameNameAsEach(slots [][]string) SearchRule {
	r := SearchRule{key: searchNameSlotsRule.key}
	for _, names := range slots {
		if len(names) > 0 {
			r.slots = append(r.slots, append([]string(nil), names...))
		}
	}
	return r
}

// NameSlotsUnion is every name of every slot: the per-card predicate a
// search over the slots lists its candidates with.
func NameSlotsUnion(slots [][]string) map[string]bool {
	out := map[string]bool{}
	for _, names := range slots {
		for _, n := range names {
			out[n] = true
		}
	}
	return out
}

// namesFitSlots reports whether every picked card can be given its own
// slot, one it shares a name with (CR 201.2a).
func namesFitSlots(picked []Card, slots [][]string) bool {
	if len(picked) > len(slots) {
		return false
	}
	owner := make([]int, len(slots)) // slot -> picked index + 1, 0 = free
	var try func(i int, seen []bool) bool
	try = func(i int, seen []bool) bool {
		for s, names := range slots {
			if seen[s] || !sharesAName(picked[i], names) {
				continue
			}
			seen[s] = true
			if owner[s] == 0 || try(owner[s]-1, seen) {
				owner[s] = i + 1
				return true
			}
		}
		return false
	}
	for i := range picked {
		if !try(i, make([]bool, len(slots))) {
			return false
		}
	}
	return true
}

// sharesAName reports whether c has one of names (CR 201.2a).
func sharesAName(c Card, names []string) bool {
	for _, n := range names {
		if HasName(c, n) {
			return true
		}
	}
	return false
}

// cloneNameSlots is a deep copy.
func cloneNameSlots(slots [][]string) [][]string {
	if len(slots) == 0 {
		return nil
	}
	out := make([][]string, len(slots))
	for i, s := range slots {
		out[i] = append([]string(nil), s...)
	}
	return out
}
