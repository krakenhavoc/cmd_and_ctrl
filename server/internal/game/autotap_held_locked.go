package game

// autotap_held_locked.go — #9973 (tap105). The bot's own main phase
// locks the sources its turn plan's next cast needs (the cast's
// LockedSources, legal.Options.KeepManaSources), and the held-card judge
// reads a held card's payability from the sources the payment leaves
// with the locks left out too, as the reserve is spoken for. So between
// two plans that leave as many held cards payable beside the reserve, it
// could not tell the one that strands a held card from the one that keeps
// it castable in the reserve's place. Kamber, the Plunderer {3}{B} with
// a Swamp and a Plains locked for Predators' Hour {1}{B} was paid with
// Clifftop Retreat, both Mountains and a Swamp: Isolated Chapel was left
// beside the reserve, and Glittering Stockpile {2}{R} with it (T6, seed
// 15110602, turn 10). A Mountain left instead keeps both payable.
//
// Two changes, both in the judge (heldJudge.judge):
//
//   - reservedHeld: a held card the locks alone pay for is the one the
//     reserve was kept for, and counts as payable whichever plan pays.
//     Without it a plan that left a second source for it counted it
//     payable again beside its own reserve (Gonti, below).
//   - lockedPayable: the held cards payable with the locks put back. It
//     ranks after every held-card count that leaves them out (heldScore),
//     so it never trades a card payable beside the reserve for one
//     payable only in its place.
//
// Ordering only, like every key of heldScore: the plans weighed are the
// climb's own, from the same candidates, the locks still excluded.

import "github.com/google/uuid"

// lockedPayable is how many held cards could be paid for from the sources
// not in `out`, with the payment's locked sources back among them. Zero
// for a payment with no locks.
func (j *heldJudge) lockedPayable(out map[uuid.UUID]bool) int {
	if j.wish == nil || len(j.wish.spend.locked) == 0 {
		return 0
	}
	with := make(map[uuid.UUID]bool, len(out))
	for id, v := range out {
		with[id] = v
	}
	back := false
	for _, id := range j.wish.spend.locked {
		if with[id] {
			delete(with, id)
			back = true
		}
	}
	if !back {
		return 0
	}
	n := 0
	for _, h := range j.held {
		if j.payable(h, with) {
			n++
		}
	}
	return n
}

// reservedHeld is, by index into j.held, the held cards the payment's
// locked sources alone could pay for: the cards the reserve was kept for
// (Slither Blade's {U} for the one Island locked, T3, seed 15110302, turn
// 7). judge counts each payable whatever the plan, as the locks stay
// untapped whichever plan pays. Without it a plan that left a second
// Island counted Slither Blade payable beside its own reserve, and beat
// the plan that kept two Swamps for Nashi, Moon Sage's Scion {1}{B}{B}
// with the locked Island. Nil for a payment with no locks; read once per
// judge, as the locks and the held cards are the payment's own.
func (j *heldJudge) reservedHeld(sources []tapSource) []bool {
	if j.reservedRead {
		return j.reserved
	}
	j.reservedRead = true
	if j.wish == nil || len(j.wish.spend.locked) == 0 || len(j.held) == 0 {
		return nil
	}
	locked := make(map[uuid.UUID]bool, len(j.wish.spend.locked))
	for _, id := range j.wish.spend.locked {
		locked[id] = true
	}
	// Everything but the locks is out: the base exclusions, less the
	// locks themselves, and every other source.
	out := make(map[uuid.UUID]bool, len(j.base)+len(sources))
	for id, v := range j.base {
		if !locked[id] {
			out[id] = v
		}
	}
	for _, s := range sources {
		if !locked[s.CardID] {
			out[s.CardID] = true
		}
	}
	saved, tapped := j.solves, j.tapped
	j.tapped = nil
	var res []bool
	for i, h := range j.held {
		// A land from hand is no part of the reserve: count the card as
		// the reserve's only when the locks pay it with no land drop.
		lands := j.lands
		j.lands = nil
		ok := j.payable(h, out)
		j.lands = lands
		if !ok {
			continue
		}
		if res == nil {
			res = make([]bool, len(j.held))
		}
		res[i] = true
	}
	j.solves, j.tapped = saved, tapped
	j.reserved = res
	return res
}
