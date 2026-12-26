package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestTreasureCompletesCast is #8389: in the bot's main phase, a Treasure
// is a full mana source when one more mana casts a hand card the open
// mana can't, and half a source when the open mana already casts it, off
// the main phase, or with the switch off.
func TestTreasureCompletesCast(t *testing.T) {
	cfg := DefaultConfig()
	land := func(id string, tapped bool) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: "Forest", Controller: "me", TypeLine: "Basic Land — Forest", Tapped: tapped,
			ManaAbilities: []protocol.ManaAbilityView{{Index: 0, Ref: "land:G", Label: "Add {G}", TapCost: true, Produced: "{G}"}}}
	}
	build := func(open int, main bool) *state {
		v := &protocol.GameView{}
		for i := 0; i < 6; i++ {
			v.Battlefield.Cards = append(v.Battlefield.Cards, land(string(rune('a'+i)), i >= open))
		}
		seat := &protocol.PlayerView{ID: "me"}
		seat.Hand.Cards = []protocol.CardView{{InstanceID: "tracker", Name: "Tireless Tracker", TypeLine: "Creature — Human Scout", ManaCost: "{2}{G}"}}
		st := &state{me: "me", w: cfg.Weights, view: v, seat: seat, myTurn: main, sorcerySpeed: main}
		st.bf = map[string]*protocol.CardView{}
		for i := range v.Battlefield.Cards {
			st.bf[v.Battlefield.Cards[i].InstanceID] = &v.Battlefield.Cards[i]
		}
		st.mine = map[string]*protocol.CardView{"tracker": &seat.Hand.Cards[0]}
		return st
	}
	if got := build(2, true).convertTokenValue(cfg, true); got != cfg.Weights.ManaSource {
		t.Errorf("two open, a 3-drop in hand: Treasure %.2f, want a full source %.2f", got, cfg.Weights.ManaSource)
	}
	half := cfg.Weights.ManaSource / 2
	if got := build(3, true).convertTokenValue(cfg, true); got != half {
		t.Errorf("three open: Treasure %.2f, want half a source %.2f", got, half)
	}
	if got := build(2, false).convertTokenValue(cfg, true); got != half {
		t.Errorf("off the main phase: Treasure %.2f, want %.2f", got, half)
	}
	off := cfg
	off.ConvertTreasureCompletesCast = false
	if got := build(2, true).convertTokenValue(off, true); got != half {
		t.Errorf("switch off: Treasure %.2f, want %.2f", got, half)
	}
}
