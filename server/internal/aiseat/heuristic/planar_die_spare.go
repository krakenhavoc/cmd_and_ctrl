package heuristic

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// planar_die_spare.go is Config.RollSpareManaDie (#8328): the bot pays
// for a planar die roll with the mana its own turn would otherwise lose.
//
// CR 901.9b: the planar die costs {0} the first time a turn and {1} more
// each time after. valueOfPlanarDie takes the free roll and prices every
// paid one at -1, so the bot never paid. In bot139's 24 Planechase games
// the table rolled 888 times, every one free, while 167 of the bot's own
// turns ended "nothing worth doing" with untapped lands and no instant
// in hand: 12 lands under Strixhaven Rivalry (seed 1390000, turn 8),
// whose chaos doubles the counters on the planar controller's
// permanents.
//
// In the bot's last main phase with an empty stack (ADR 0126 §5's
// leftover window, st.leftover) that mana empties when the step ends.
// A {N} roll there buys a 1-in-6 chaos, the planar controller's own
// trigger (dice_ignore.go reads it so too), and a 1-in-6 planeswalk, for
// nothing the bot keeps. So, with the switch on, a pass the bot makes
// there without a hold is replaced by the roll when:
//
//   - the roll's {N} is generic and the bot has at least N untapped lands
//     that make mana, so the payment taps lands and spends no Treasure;
//   - no card in its hand can be cast at instant speed, which an open
//     land would pay for on another player's turn;
//   - no face-up plane declares a sweep row (Astral Arena's 2 damage to
//     each creature on chaos), nor has a row that discards the bot's
//     hand (Academy at Tolaria West's "discard your hand" on chaos): the
//     bot doesn't price chaos rows, and these are the two it can tell
//     hurt it. The free roll still takes that risk, as before.
//
// A hold's pass (heldPass), the first main phase and other players'
// turns are unchanged, and the free roll stays valueOfPlanarDie's. After
// the roll the seat has priority again (CR 117.3c) and the next window
// decides afresh, so it rolls again only while the next {N+1} still
// passes these checks.
//
// Off (BaselineConfig and the arena's `heuristic-without:RollSpareManaDie`)
// the pass stands, as before.

// planeDiscardsHandWords is the row label of a plane's "discard your
// hand" (Academy at Tolaria West, cards/a/academy_at_tolaria_west.go).
const planeDiscardsHandWords = "discard your hand"

// rollSpareManaDie returns the paid planar die roll to take in place of
// the leftover-window pass d, and true, or d and false.
func (p *Policy) rollSpareManaDie(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.RollSpareManaDie || !st.sorcerySpeed || !st.leftover || st.view == nil || st.view.Planechase == nil {
		return d, false
	}
	if d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindPass || heldPass(moves, d) {
		return d, false
	}
	n, ok := genericDieCost(st.view.Planechase.DieCost)
	if !ok || n == 0 || st.untappedManaLands() < n || st.instantInHand() || p.spareRollHurts(st) {
		return d, false
	}
	for i, m := range moves {
		if m.Kind != legal.KindSpecialAction || decode[specialActionParams](m.Params).Kind != "planar_die" {
			continue
		}
		return aiseat.Decision{Index: i, Reason: fmt.Sprintf("%s with mana the turn would lose (%s)", m.Label, st.view.Planechase.DieCost)}, true
	}
	return d, false
}

// spareRollHurts is the plane gate: with Config.PriceChaosRows the
// face-up planes' priced chaos (chaos_price.go, #8337), else the two rows
// planeDeclaresSweep can tell hurt the bot.
func (p *Policy) spareRollHurts(st *state) bool {
	if p.cfg.PriceChaosRows {
		return st.chaosHurts(p.cfg)
	}
	return st.planeDeclaresSweep()
}

// genericDieCost is the N of a "{N}" die cost.
func genericDieCost(cost string) (int, bool) {
	if !strings.HasPrefix(cost, "{") || !strings.HasSuffix(cost, "}") || strings.Count(cost, "{") != 1 {
		return 0, false
	}
	n, err := strconv.Atoi(cost[1 : len(cost)-1])
	return n, err == nil && n >= 0
}

// untappedManaLands counts the bot's untapped lands with a mana ability.
func (st *state) untappedManaLands() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && !c.Tapped && isLand(c) && len(c.ManaAbilities) > 0 {
			n++
		}
	}
	return n
}

// instantInHand reports whether a card in the bot's hand can be cast at
// instant speed.
func (st *state) instantInHand() bool {
	for _, c := range st.seatHand() {
		if instantSpeed(&c) {
			return true
		}
	}
	return false
}

// planeDeclaresSweep reports whether a face-up planar card has a row that
// declares a sweep, or one whose label discards its controller's hand.
func (st *state) planeDeclaresSweep() bool {
	for _, c := range st.view.Planechase.FaceUp {
		for _, r := range c.AbilityRows {
			if r.Purpose != nil && r.Purpose.Sweep != nil {
				return true
			}
			if strings.Contains(strings.ToLower(r.Label), planeDiscardsHandWords) {
				return true
			}
		}
		if c.Purpose != nil && c.Purpose.Sweep != nil {
			return true
		}
	}
	return false
}
