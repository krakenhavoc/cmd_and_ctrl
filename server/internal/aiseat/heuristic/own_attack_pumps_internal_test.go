package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The pump counts while the attack is still to come, from a source in
// the swing, and only for the bot's own swing. Once the attack is
// declared, the trigger has resolved and the view carries it.
func TestOwnAttackPumpedWhileTheAttackIsToCome(t *testing.T) {
	gore := &protocol.CardView{InstanceID: "g", Controller: "me", Power: 4, Toughness: 3,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			Fires: "self_attacks", TeamPump: &protocol.PumpView{Power: 1, Toughness: 1, Keywords: []string{"trample"}}, TeamPumpMinPower: 4,
		}}}}
	hydra := &protocol.CardView{InstanceID: "h", Controller: "me", Power: 5, Toughness: 4}
	power := func(st *state, swing ...*protocol.CardView) int {
		n := 0
		for _, c := range ownAttackPumped(st, swing) {
			n += c.Power
		}
		return n
	}
	declaring := []legal.Move{{Kind: legal.KindPass}, {Kind: legal.KindAttack}}
	cases := []struct {
		name  string
		st    *state
		swing []*protocol.CardView
		want  int
	}{
		{"main phase", &state{me: "me", myTurn: true, ownAttackPumps: true, step: "precombat_main"}, []*protocol.CardView{gore, hydra}, 11},
		{"declaring", &state{me: "me", myTurn: true, ownAttackPumps: true, step: "declare_attackers", landChoices: declaring}, []*protocol.CardView{gore, hydra}, 11},
		{"declared", &state{me: "me", myTurn: true, ownAttackPumps: true, step: "declare_attackers", landChoices: declaring[:1]}, []*protocol.CardView{gore, hydra}, 9},
		{"second main phase", &state{me: "me", myTurn: true, ownAttackPumps: true, step: "postcombat_main"}, []*protocol.CardView{gore, hydra}, 9},
		{"Goreclaw stays home", &state{me: "me", myTurn: true, ownAttackPumps: true, step: "precombat_main"}, []*protocol.CardView{hydra}, 5},
		{"knob off", &state{me: "me", myTurn: true, step: "precombat_main"}, []*protocol.CardView{gore, hydra}, 9},
		{"not my turn", &state{me: "me", ownAttackPumps: true, step: "precombat_main"}, []*protocol.CardView{gore, hydra}, 9},
	}
	for _, c := range cases {
		if got := power(c.st, c.swing...); got != c.want {
			t.Errorf("%s: %d power, want %d", c.name, got, c.want)
		}
	}
	if gore.Power != 4 || hydra.Power != 5 {
		t.Errorf("the view's cards were changed")
	}
}
