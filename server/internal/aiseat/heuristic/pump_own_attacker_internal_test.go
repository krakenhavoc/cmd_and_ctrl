package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9421: declaredAgainst doesn't count an attacker with no power
// (FocusNeedsValue), so pumpAttackGain must not take one out of its
// count. It did: the count went to -1, and attackValueOf sliced with it.
func TestAPumpOnAnAttackerWithNoPowerIsPriced(t *testing.T) {
	in := teamTurnInput(0, 0, "declare_attackers", nil)
	s := in.View.Seats
	at := func(ctrl, target, power int) protocol.CardView {
		c := protocol.CardView{
			InstanceID: uuid.NewString(), Controller: s[ctrl].ID, Owner: s[ctrl].ID, TypeLine: "Creature — Wall",
			Power: power, Toughness: 3,
		}
		if target >= 0 {
			c.AttackingTarget, c.Tapped = s[target].ID, true
		}
		return c
	}
	for _, tc := range []struct {
		name  string
		board []protocol.CardView
	}{
		{"alone, no blocker", []protocol.CardView{at(0, 2, 0)}},
		{"alone, one blocker", []protocol.CardView{at(0, 2, 0), at(2, -1, 2)}},
		{"beside another attacker", []protocol.CardView{at(0, 2, 0), at(0, 2, 2), at(2, -1, 2)}},
		{"with power of its own", []protocol.CardView{at(0, 2, 1), at(2, -1, 2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in.View.Battlefield.Cards = tc.board
			p := NewWithConfig(DefaultConfig())
			st := p.newState(in)
			gain, _ := p.pumpAttackGain(st, &st.view.Battlefield.Cards[0], &protocol.PumpView{Power: 3, Toughness: 3})
			if gain <= 0 {
				t.Errorf("+3/+3 on the attacker is worth %.2f, want a gain", gain)
			}
		})
	}
}
