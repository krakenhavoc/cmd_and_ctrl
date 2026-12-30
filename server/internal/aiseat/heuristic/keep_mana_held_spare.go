package heuristic

import (
	"math/bits"
	"slices"
)

// keep_mana_held_spare.go is Config.ReserveKeepsHeldCard (#9978, #10000):
// of the source sets that pay a reserved card, the reserve takes one
// whose remainder, once the cast is paid from what is left, still pays
// another held card.
//
// sparePickFirst (keep_mana.go) takes a reserve's sources from the least
// flexible ones. Where the reserve and the cast between them spend every
// source, those narrow sources are the reserve, and the cast taps the
// flexible ones a held card needed. In seed 15110601, turn 6, Kamber, the
// Plunderer {3}{B} kept two Swamps for the plan's Predators' Hour {1}{B},
// so it tapped Spectator Seating and Isolated Chapel and the held Thrilling
// Discovery {R}{W} was stranded (#10000). A reserve of Seating and Chapel
// pays Predators' Hour as well, four Swamps pay Kamber, and the two lands
// left pay Predators' Hour or Thrilling Discovery. In seed 15130201,
// turn 7, Killer Service kept Plains, Island and Plains for Final-Word
// Phantom {2}{U} and tapped Command Tower, so the held Mission Briefing
// {U}{U} was stranded (#9978).
//
// The held cards protected are those newManaKeep reads (instants and
// flash, and the rest in the bot's own main phase) other than the spell
// being paid, the card being reserved for, and the turn plan's members,
// which reserve for themselves. A pick is scored by how many of them the
// remainder pays, each on its own, and, when it pays none, by how many
// of their colours it makes. The first pick wins every tie, so a board
// where no other pick does better is paid as before. A pick never takes
// more sources than the first one did, and the cast must stay payable
// beside it.

// heldSpareMaxSources is the most free sources sparePick tries every set
// of; with more it keeps the first pick.
const heldSpareMaxSources = 14

// sparePick is sparePickFirst, then (with keepsHeld) the pick of the same
// size or smaller that leaves the most other held cards payable.
func (k *manaKeep) sparePick(id string, cost, cast manaCost, castColours manaUnit, taken map[int]bool) ([]keepPick, bool) {
	pick, ok := k.sparePickFirst(cost, cast, castColours, taken)
	if !ok || !k.keepsHeld {
		return pick, ok
	}
	guard := k.heldToGuard(id)
	if len(guard) == 0 {
		return pick, ok
	}
	var colours manaUnit
	for _, h := range guard {
		for _, sym := range h.cost.colored {
			colours |= sym & manaAny
		}
	}
	best, bestScore := pick, k.heldScore(pick, guard, colours, cast, taken)
	if bestScore.paid == len(guard) {
		return pick, ok
	}
	var free []int
	for i := range k.sources {
		if !taken[i] {
			free = append(free, i)
		}
	}
	if len(free) > heldSpareMaxSources || len(k.sources) > 64 {
		return pick, ok
	}
	seen := map[uint64]bool{pickMask(pick): true}
	for mask := range uint64(1) << len(free) {
		if bits.OnesCount64(mask) != len(pick) {
			continue
		}
		// The sources outside this set are off limits to the reserve.
		off := make(map[int]bool, len(taken)+len(free))
		for i := range taken {
			off[i] = true
		}
		for j, i := range free {
			if mask&(1<<j) == 0 {
				off[i] = true
			}
		}
		cand, ok := k.payWith(cost, off, castColours, true)
		if !ok {
			continue
		}
		m := pickMask(cand)
		if seen[m] {
			continue
		}
		seen[m] = true
		if s := k.heldScore(cand, guard, colours, cast, taken); s.better(bestScore) {
			best, bestScore = cand, s
		}
	}
	return best, true
}

// heldToGuard is the held cards a reserve for card id keeps payable.
func (k *manaKeep) heldToGuard(id string) []keepHeld {
	var out []keepHeld
	for _, h := range k.held {
		if h.id == id || h.id == k.casting || slices.ContainsFunc(k.planned, func(m keepHeld) bool { return m.id == h.id }) {
			continue
		}
		out = append(out, h)
	}
	return out
}

// heldSpareScore is what a reserve's remainder keeps: the held cards it
// pays, and the held cards' colours it makes. paid is -1 when the cast
// cannot be paid beside the reserve.
type heldSpareScore struct {
	paid, colours int
}

// better reports whether s beats o: more held cards paid, or, when
// neither pays one, more of their colours made. Between two picks that
// each pay a held card the first is kept: a hand-labelled position
// (tap-reserve-26fa5367-1044-s0) keeps both blue duals for Counterspell
// over Path of Ancestry, which made one more colour.
func (s heldSpareScore) better(o heldSpareScore) bool {
	if s.paid != o.paid {
		return s.paid > o.paid
	}
	return s.paid == 0 && s.colours > o.colours
}

// heldScore scores reserve pick: the cast is paid from the sources
// neither taken nor picked, sparing the held cards' colours where it can,
// and the held cards are each paid from what is left, the pick included.
func (k *manaKeep) heldScore(pick []keepPick, guard []keepHeld, colours manaUnit, cast manaCost, taken map[int]bool) heldSpareScore {
	off := make(map[int]bool, len(taken)+len(pick))
	for i := range taken {
		off[i] = true
	}
	for _, p := range pick {
		off[p.idx] = true
	}
	castPick, ok := k.payWith(cast, off, colours, true)
	if !ok {
		return heldSpareScore{paid: -1}
	}
	spent := make(map[int]bool, len(taken)+len(castPick))
	for i := range taken {
		spent[i] = true
	}
	for _, p := range castPick {
		spent[p.idx] = true
	}
	var s heldSpareScore
	for _, h := range guard {
		if _, ok := k.payWith(h.cost, spent, 0, true); ok {
			s.paid++
		}
	}
	var made manaUnit
	for i := range k.sources {
		if spent[i] {
			continue
		}
		for _, u := range k.sources[i].units {
			made |= u & colours
		}
	}
	s.colours = bits.OnesCount32(uint32(made))
	return s
}

// pickMask is the set of sources a pick takes, as a bitmask by index.
func pickMask(pick []keepPick) uint64 {
	var m uint64
	for _, p := range pick {
		m |= 1 << p.idx
	}
	return m
}
