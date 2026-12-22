package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// switch_pt_picks_test.go is #7295's Config.PriceSwitchPicks
// (switch_pt_picks.go), from #3615 judged29.

const behemothPick = "any number of target creatures"

// TestInversionBehemothLeavesItsSickCreaturesAlone pins
// judged-ccb83300-643-s2: at begin combat, Ulalek (2/5) and the Behemoth
// (2/9) are summoning sick, and the bot switched both and an opponent's 4/4
// Elemental. Neither can attack, so the switch only leaves them X/2.
func TestInversionBehemothLeavesItsSickCreaturesAlone(t *testing.T) {
	const id = "judged-ccb83300-643-s2"
	got := pickedLabel(t, DefaultConfig(), id)
	if got != behemothPick && got != behemothPick+" targeting Elemental" {
		t.Fatalf("with PriceSwitchPicks the Behemoth switched %q, want nothing or the Elemental alone", got)
	}
	off := DefaultConfig()
	off.PriceSwitchPicks = false
	if got := pickedLabel(t, off, id); got != behemothPick+" targeting Elemental and Ulalek, Fused Atrocity and Inversion Behemoth" {
		t.Fatalf("without PriceSwitchPicks the Behemoth switched %q, want all three (the window as played)", got)
	}
}

// TestASwitchPricesEachCreatureByWhatItDoes: the guard. The Behemoth that
// can attack is switched to a 9/2; one that is tapped, or a 5/5, is not; an
// opponent's 0/4 dies to the switch and a 4/4 does not.
func TestASwitchPricesEachCreatureByWhatItDoes(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	in := loadStrengthPosition(t, "judged-ccb83300-643-s2")
	st := p.newState(in)
	var ch *protocol.PendingChoiceView
	for i := range in.View.PendingChoices {
		if in.View.PendingChoices[i].Chooser == st.me {
			ch = &in.View.PendingChoices[i]
		}
	}
	if ch == nil {
		t.Fatal("the window owes no choice")
	}
	ready := &protocol.CardView{InstanceID: "ready", Name: "Inversion Behemoth", TypeLine: "Creature — Eldrazi", Controller: st.me, Power: 2, Toughness: 9}
	tapped := &protocol.CardView{InstanceID: "tapped", Name: "Inversion Behemoth", TypeLine: "Creature — Eldrazi", Controller: st.me, Power: 2, Toughness: 9, Tapped: true}
	square := &protocol.CardView{InstanceID: "square", Name: "Bear", TypeLine: "Creature — Bear", Controller: st.me, Power: 5, Toughness: 5}
	wall := &protocol.CardView{InstanceID: "wall", Name: "Wall", TypeLine: "Creature — Wall", Controller: "them", Power: 0, Toughness: 4}
	bear := &protocol.CardView{InstanceID: "bear", Name: "Big Bear", TypeLine: "Creature — Bear", Controller: "them", Power: 4, Toughness: 4}
	for _, c := range []*protocol.CardView{ready, tapped, square, wall, bear} {
		st.bf[c.InstanceID] = c
	}
	value := func(id string) float64 {
		v, ok := p.switchPickValue(st, ch, []targetRef{{Kind: "card", ID: id}})
		if !ok {
			t.Fatal("the Behemoth's wording is not read as a switch")
		}
		return v
	}
	if v := value("ready"); v <= 0 {
		t.Errorf("an untapped 2/9 that can attack: %.2f, want a gain", v)
	}
	if v := value("tapped"); v >= 0 {
		t.Errorf("a tapped 2/9: %.2f, want a cost", v)
	}
	if v := value("square"); v >= 0 {
		t.Errorf("a 5/5: %.2f, want a cost", v)
	}
	if v := value("wall"); v <= 0 {
		t.Errorf("an opponent's 0/4, which the switch kills: %.2f, want its removal price", v)
	}
	if v := value("bear"); v != 0 {
		t.Errorf("an opponent's 4/4: %.2f, want nothing", v)
	}
}
