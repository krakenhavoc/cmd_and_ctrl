package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6638: several amplifiers are counted in the order the damaged player
// would choose (CR 616.1): every multiplier, then every addition.
func TestAmpDamageOrder(t *testing.T) {
	torbran := &protocol.DamageBonusView{Plus: 2, Colors: "R"}
	fiery := &protocol.DamageBonusView{Times: 3}
	red, blue := []string{"R"}, []string{"U"}
	for _, c := range []struct {
		name string
		d    int
		cols []string
		amps []*protocol.DamageBonusView
		want int
	}{
		{"Torbran on a red 1", 1, red, []*protocol.DamageBonusView{torbran}, 3},
		{"Torbran on a blue 1", 1, blue, []*protocol.DamageBonusView{torbran}, 1},
		{"Fiery Emancipation on anything", 2, blue, []*protocol.DamageBonusView{fiery}, 6},
		{"both: ×3 then +2, either order declared", 1, red, []*protocol.DamageBonusView{torbran, fiery}, 5},
		{"both, the other way round", 1, red, []*protocol.DamageBonusView{fiery, torbran}, 5},
		{"no damage stays none", 0, red, []*protocol.DamageBonusView{torbran, fiery}, 0},
	} {
		if got := ampDamage(c.d, c.cols, c.amps); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// The attackers' power carries their controller's amplifiers, the line's
// extra ones on the bot's own, and the view's cards are untouched.
func TestAmpAttackersCopies(t *testing.T) {
	amp := &protocol.CardView{InstanceID: "t", Controller: "me", Power: 2, Colors: []string{"R"},
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "R"}}}
	gob := &protocol.CardView{InstanceID: "g", Controller: "me", Power: 1, Colors: []string{"R"}}
	theirs := &protocol.CardView{InstanceID: "o", Controller: "opp", Power: 1, Colors: []string{"R"}}
	view := &protocol.GameView{}
	view.Battlefield.Cards = []protocol.CardView{*amp, *gob, *theirs}
	st := &state{me: "me", view: view, damageAmps: true}
	out := ampAttackers(st, []*protocol.CardView{gob, theirs}, nil)
	if out[0].Power != 3 || out[1].Power != 1 {
		t.Errorf("powers %d and %d, want 3 (Torbran's) and 1 (not theirs)", out[0].Power, out[1].Power)
	}
	if gob.Power != 1 {
		t.Errorf("the view's Goblin was changed to %d", gob.Power)
	}
	out = ampAttackers(st, []*protocol.CardView{gob}, []*protocol.DamageBonusView{{Times: 3}})
	if out[0].Power != 5 {
		t.Errorf("Torbran and a line's triple make the Goblin %d, want 5", out[0].Power)
	}
	st.damageAmps = false
	if out := ampAttackers(st, []*protocol.CardView{gob}, nil); out[0] != gob {
		t.Errorf("with the config off the attackers are as they are")
	}
}
