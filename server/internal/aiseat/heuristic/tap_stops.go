package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_stops.go is #7319's Config.TapStopsAttackers: a tapper ("{1}{W},
// {T}: Tap target creature.") is used on the attacker it stops, and never
// on the bot's own permanent.
//
// #6968's PriceTapPicks (tap_targets.go) prices a tap-only row's pick of
// an opposing creature, on its controller's turn before attackers, at a
// share of the creature for the attack it does not make. The tapper's own
// {T} is charged by #6791's TapKeepsBlockers (tap_keep.go) as a blocker
// gone until the bot's untap: the crack-back with the tapper home, less
// the crack-back without it. Both crack-backs counted the very attacker
// the tap stops, so the tapper was charged as if it stayed home to block
// it. data33 (#3615) found Giant Killer at 9 life passing at seat 1's
// beginning of combat with Goldspan Dragon (5/7 flying) untapped across
// the table: the tap priced −2.69, the 1/2 charged as the blocker for a
// flier it cannot block (cube 734104 A, seat 0, turn 11; Vein Ripper on
// turn 12 at −1.36). In 948 offers over seven turns it was used twice,
// once in seat 3's end step on its own Giant Killer, at the leftover
// window's flat price: a tap that stops nothing.
//
// With the switch on:
//   - an opposing creature the row taps on its controller's turn before
//     attackers are declared (the window tapPicksValue prices) is left
//     out of both crack-backs tapKeepExtra compares: it attacks nobody
//     this cycle, so the tapper is charged only for the other attackers
//     it would have met;
//   - a tap-only row aimed at the bot's own permanent is refused
//     (emptyActivation).
//
// Off (BaselineConfig and the arena's `heuristic-tapkeepsattacker`) both
// are priced as before.

// tapStopsAttack reports whether tapping c now keeps it out of an attack
// this turn cycle: an opposing untapped creature that could attack, on
// its controller's turn before attackers are declared.
func (st *state) tapStopsAttack(c *protocol.CardView) bool {
	if c == nil || c.Tapped || c.Controller == st.me || !isCreature(c) || st.myTurn {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return false
	}
	as := st.view.Turn.ActiveSeat
	if as < 0 || as >= len(st.view.Seats) || !st.isActive(c.Controller) {
		return false
	}
	return c.Power > 0 && !hasKeyword(c, "defender") && (!c.SummoningSick || hasKeyword(c, "haste"))
}

// tapStopsSkip is the opposing creatures activation cp taps before they
// can attack, under Config.TapStopsAttackers: the picks of a tap-only row
// that tapStopsAttack holds for. Nil otherwise.
func (p *Policy) tapStopsSkip(st *state, src *protocol.CardView, cp activateParams) map[string]bool {
	if !p.cfg.TapStopsAttackers || !p.cfg.PriceTapPicks || src == nil {
		return nil
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !tapOnlyLabel(row.Label) {
		return nil
	}
	var skip map[string]bool
	for _, t := range cp.Targets {
		if c := st.bf[t.ID]; t.Kind != "player" && st.tapStopsAttack(c) {
			if skip == nil {
				skip = map[string]bool{}
			}
			skip[c.InstanceID] = true
		}
	}
	return skip
}

// tapsOwn reports whether a pick is a permanent the bot controls, or,
// with Config.TapsSpareTeammate (#10044), one its teammate controls. At
// Two-Headed Giant, seed 15820902 turn 8, Drowner of Hope sacrificed a
// Scion to tap the teammate's Valgavoth in the team's own precombat main
// phase, at +0.20, the price of tapping an opponent's creature: the team
// lost the attack. In the other team's turn it is a blocker lost.
func (st *state) tapsOwn(targets []targetRef) bool {
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && (c.Controller == st.me || st.tapsMates && st.mate(c.Controller)) {
			return true
		}
	}
	return false
}

// tapsMateCard reports whether c is the bot's teammate's permanent, read
// under Config.TapsSpareTeammate (#10134): a tap of it stops nothing of
// an opponent's.
func (st *state) tapsMateCard(c *protocol.CardView) bool {
	return st.tapsMates && st.mateCard(c)
}
