package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Beastmaster Ascension's anthem joins the swing only when the creatures
// the bot declares bring its quest counters to seven: a token put onto
// the battlefield attacking adds no counter but gets the pump, an
// Ascension already at seven adds nothing (the view shows it), and the
// switch off adds nothing.
func TestCounterAnthemPumpsAtTheThreshold(t *testing.T) {
	asc := protocol.CardView{InstanceID: "a", Name: "Beastmaster Ascension", Controller: "me", TypeLine: "Enchantment",
		Counters: map[string]int{"quest": 5},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "creature_attacks",
			CounterAnthem: &protocol.CounterAnthemView{Kind: "quest", Threshold: 7, Pump: protocol.PumpView{Power: 5, Toughness: 5}}}}}}
	s1 := &protocol.CardView{InstanceID: "s1", Controller: "me", TypeLine: "Creature — Spider", Power: 1, Toughness: 2}
	s2 := &protocol.CardView{InstanceID: "s2", Controller: "me", TypeLine: "Creature — Spider", Power: 1, Toughness: 2}
	tok := &protocol.CardView{InstanceID: "attack-token:x:0:0", Controller: "me", TypeLine: "Token Creature", Power: 1, Toughness: 1}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{asc, *s1, *s2}}}
	st := &state{me: "me", myTurn: true, counterAnthems: true, step: "precombat_main", view: v,
		bf: map[string]*protocol.CardView{"a": &v.Battlefield.Cards[0]}, stack: map[string]*protocol.CardView{}}

	if got := counterAnthemPumped(st, []*protocol.CardView{s1, tok}); got[0].Power != 1 {
		t.Errorf("one declared attacker at 5 counters: Spider at %d power, want 1 (6 counters, no anthem)", got[0].Power)
	}
	got := counterAnthemPumped(st, []*protocol.CardView{s1, s2, tok})
	if got[0].Power != 6 || got[0].Toughness != 7 || got[2].Power != 6 {
		t.Errorf("two declared attackers at 5 counters: %d/%d and token %d, want 6/7 and 6", got[0].Power, got[0].Toughness, got[2].Power)
	}
	if s1.Power != 1 {
		t.Errorf("the view's Spider changed to %d power", s1.Power)
	}
	v.Battlefield.Cards[0].Counters["quest"] = 7
	if got := counterAnthemPumped(st, []*protocol.CardView{s1, s2}); got[0].Power != 1 {
		t.Errorf("already at seven: Spider at %d, want 1 (the view already shows the anthem)", got[0].Power)
	}
	v.Battlefield.Cards[0].Counters["quest"] = 5
	st.step = "declare_blockers"
	if got := counterAnthemPumped(st, []*protocol.CardView{s1, s2}); got[0].Power != 1 {
		t.Errorf("attack already declared: Spider at %d, want 1", got[0].Power)
	}
	st.step = "precombat_main"
	st.counterAnthems = false
	if got := counterAnthemPumped(st, []*protocol.CardView{s1, s2}); got[0].Power != 1 {
		t.Errorf("switch off: Spider at %d, want 1", got[0].Power)
	}
}
