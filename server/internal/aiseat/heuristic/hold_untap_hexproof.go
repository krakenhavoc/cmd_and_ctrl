package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_untap_hexproof.go is Config.UntapHexproofReleasesHold (#10007,
// judged131): held removal is not held past the one window its pick can
// be targeted in.
//
// In seed 13110200 (heads-up, round 6) selesnya-tokens held Generous Gift
// through its own turn, "hold for an opponent's turn", with Dragonlord
// Ojutai ("has hexproof as long as it's untapped") tapped from its attack:
// Gift at Ojutai priced 1.38 against the pass's 0. Ojutai untapped, took
// Lightning Greaves, and won the game. HoldInstantRemoval (hold_removal.go)
// waits for the next opponent's turn, but that turn starts with the pick's
// controller's untap step, and the pick's hexproof comes back with it.
//
// With the switch a held cast is released on the bot's own turn when a pick
// is tapped, its controller takes the next turn, and one of its static rows
// grants it hexproof (or shroud) only while it is untapped. KeepBestPick
// (held_pick.go) then leaves that cast at its pick: the card's other, held
// picks can still be answered on the turn the hold waits for, and this one
// can't. judged27's judged-7ee8ed43-1859-s0 (Path to Exile at a tapped
// Ojutai, not at High Fae Trickster) is the case.

// untapHexproofLosesWindow reports whether cast m picks such a permanent.
func (p *Policy) untapHexproofLosesWindow(st *state, m legal.Move) bool {
	if !p.cfg.UntapHexproofReleasesHold || !st.myTurn || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return false
	}
	next := st.nextOpponent()
	for _, t := range spellTargets(card, cp) {
		if t.Kind != "card" {
			continue
		}
		if c := st.bf[t.ID]; c != nil && c.Tapped && c.Controller != st.me && c.Controller == next && untapHexproof(c) {
			return true
		}
	}
	return false
}

// untapHexproof reports whether c has a static row granting it hexproof or
// shroud as long as it is untapped (Dragonlord Ojutai, Paradise Druid).
func untapHexproof(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		l := strings.ToLower(r.Label)
		if (strings.Contains(l, "hexproof") || strings.Contains(l, "shroud")) &&
			(strings.Contains(l, "as long as it's untapped") || strings.Contains(l, "as long as it’s untapped")) {
			return true
		}
	}
	return false
}
