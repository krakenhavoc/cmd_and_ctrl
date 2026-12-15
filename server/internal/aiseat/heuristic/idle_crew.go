package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// idle_crew.go is #6615's Config.PriceIdleCrew: a crew activation that
// cannot pay off this turn is priced below passing.
//
// Crew makes a Vehicle an artifact creature until end of turn (CR
// 702.122a), and the only thing the bot does with that creature is
// attack or block with it. So crewing buys nothing when:
//
//   - the Vehicle is a creature already: crewing it again changes
//     nothing (a "becomes crewed" payoff is not on the wire);
//   - it is the bot's turn and no declare-attackers step is left;
//   - it is an opponent's turn and no declare-blockers step is left.
//
// Priced at the flat ActivateBase, a crew in an opponent's end step beat
// passing every time it was offered. A seat with a Thopter Fabricator and
// a board of Thopters crewed it 26 times in one end step, tapping a fresh
// Thopter each time, until the CR 732 breaker named the Crew ability as
// a loop and the lockstep table came to rest (#6615, the shape of #2449,
// #2500 and #2777). A saddle (it is sorcery speed) and Mossbridge
// Troll's tap-for-power row ride the same fields and are left alone.

// idleCrewValue is an idle crew's price: below passing, like
// zeroXActivation, because it is a repeatable no-op.
const idleCrewValue = -1.0

// idleCrew reports whether crewing src with row buys nothing this turn.
func (st *state) idleCrew(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil || row.CrewCost <= 0 || row.Saddle || row.TapPower {
		return false
	}
	if isCreature(src) {
		return true
	}
	want := "declare_blockers"
	if st.myTurn {
		want = "declare_attackers"
	}
	return !stepAhead(st.view, want)
}

// stepAhead reports whether step is still to come this turn.
func stepAhead(v *protocol.GameView, step string) bool {
	if v == nil {
		return false
	}
	for _, u := range v.Turn.Upcoming {
		if u.Step == step {
			return true
		}
	}
	return false
}
