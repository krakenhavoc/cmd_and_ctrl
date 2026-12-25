package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_removal_picks.go is #8045's Config.HoldRemovalEveryPick: held
// removal with several picks keeps its mana like one with a single pick.
//
// HoldInstantRemoval (hold_removal.go) holds an instant whose every pick
// is an opposing creature it removes, and HoldRemovalMana (#6770) makes
// it a hold card for holdup.go, so the main phase weighs keeping its mana
// open against the development that spends it. The hold card needed one
// pick (removalHoldPick), so a cast with two had none: Curtains' Call at
// Goldspan Dragon and Lamentation (+19.47) was held while Keiga, the Tide
// Star (+7.21) spent six of seven mana, and it was never cast (data79,
// seed 7979307, turn 7).
//
// Now each of a cast's card targets is a pick, as long as there are
// several, all of them cards, and none is a damage pick (which
// removalHoldPick leaves out for its own reason). The hold is priced as
// before, at holdRemovalShare of the cast, and the set that keeps its
// mana leaves out every other cast at any of its picks.

// removalHoldPicks is every pick of a held removal cast with more than
// one card target, or nil.
func (p *Policy) removalHoldPicks(card *protocol.CardView, cp castParams) []string {
	if !p.cfg.HoldRemovalEveryPick {
		return nil
	}
	ts := spellTargets(card, cp)
	if len(ts) < 2 {
		return nil
	}
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		if t.Kind != "card" {
			return nil
		}
		if e := castEntryFor(card, cp, t); e != nil && (e.Damage > 0 || e.DamageIsX || e.DamagePerTapped > 0) {
			return nil
		}
		out = append(out, t.ID)
	}
	return out
}

// picks is every pick of the anchor's hold card.
func (a holdAnchor) picks() []string {
	if a.pick == "" {
		return nil
	}
	return append([]string{a.pick}, a.morePicks...)
}

// castPicksAny reports whether move m is a cast at any of picks.
func castPicksAny(m legal.Move, picks []string) bool {
	for _, id := range picks {
		if castPicks(m, id) {
			return true
		}
	}
	return false
}
