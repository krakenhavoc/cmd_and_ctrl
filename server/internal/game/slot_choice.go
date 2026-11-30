package game

// slot_choice.go — "chooses an artifact, a creature, and a land", "chooses
// one card of each color": a choice of one object for each of several
// slots, where an object may fit more than one slot (an artifact creature,
// a multicoloured card). S82 seam, #5458; ADR 0230.
//
//	101.4  If multiple players would make choices and/or take actions at
//	       the same time, the active player … makes any choices required,
//	       then the next player in turn order … Then the actions happen
//	       simultaneously.
//
// THE RULE (the owner's fallback, 2026-11-30): the official rulings on
// whether one object may fill more than one slot could not be read (the
// session's network refused api.scryfall.com), so each slot is filled by a
// different object: an artifact creature may be chosen as the artifact or
// as the creature, not as both, and a white-blue card fills the white slot
// or the blue one. A player fills as many slots as their objects can (CR
// 101.4's "makes any choices required"): the choice must be a set of
// objects that can be matched to that many different slots, which is the
// largest number any matching reaches. Both are a bipartite matching,
// asked here once for every card that uses them.

// SlotFits reports whether a card can fill one slot.
type SlotFits func(Card) bool

// MaxDistinctSlotFill is the most slots `cards` can fill with a different
// card in each: the size of a maximum matching between cards and the
// slots each fits.
func MaxDistinctSlotFill(cards []Card, slots []SlotFits) int {
	return slotMatching(cards, slots)
}

// FillsDistinctSlots reports whether every card in `picked` can be given a
// different slot it fits: a matching that covers the whole pick.
func FillsDistinctSlots(picked []Card, slots []SlotFits) bool {
	return len(picked) <= len(slots) && slotMatching(picked, slots) == len(picked)
}

// slotMatching is Kuhn's augmenting-path matching: tiny inputs (a hand, a
// board's permanents of five types), so the simple algorithm is the right
// one.
func slotMatching(cards []Card, slots []SlotFits) int {
	owner := make([]int, len(slots))
	for i := range owner {
		owner[i] = -1
	}
	var try func(c int, seen []bool) bool
	try = func(c int, seen []bool) bool {
		for s, fits := range slots {
			if seen[s] || fits == nil || !fits(cards[c]) {
				continue
			}
			seen[s] = true
			if owner[s] < 0 || try(owner[s], seen) {
				owner[s] = c
				return true
			}
		}
		return false
	}
	n := 0
	for c := range cards {
		if try(c, make([]bool, len(slots))) {
			n++
		}
	}
	return n
}
