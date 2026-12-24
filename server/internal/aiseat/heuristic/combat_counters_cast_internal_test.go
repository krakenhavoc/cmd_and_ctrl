package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCreatureCastCountsItsCombatCounters is #7671's judged-6d22fb27-1708-s1:
// Hakbal's combat trigger explores with every Merfolk the bot controls, so
// Cold-Eyed Selkie is worth more than its 1/1 body before combat.
func TestCreatureCastCountsItsCombatCounters(t *testing.T) {
	in := loadStrengthInput(t, "judged-6d22fb27-1708-s1")
	off := DefaultConfig()
	off.PriceCombatCounterCasts = false
	if got := decideLabel(t, DefaultConfig(), in); got != "Cast Cold-Eyed Selkie" {
		t.Errorf("chose %q, want Cast Cold-Eyed Selkie", got)
	}
	const adapt = "Benthic Biomancer: {1}{U}: Adapt 1"
	if got := decideLabel(t, off, in); got != adapt {
		t.Errorf("switch off: chose %q, want %q as before", got, adapt)
	}
}

func TestCombatCountersCastValue(t *testing.T) {
	merfolk := &protocol.CardView{Name: "A Merfolk", TypeLine: "Creature — Merfolk Rogue", Power: 1, Toughness: 1}
	p := New()
	value := func(card *protocol.CardView, edit func(*protocol.GameView)) float64 {
		in := loadStrengthInput(t, "judged-6d22fb27-1708-s1")
		if edit != nil {
			edit(&in.View)
		}
		return p.combatCountersCastValue(p.newState(in), card)
	}
	w := p.cfg.Weights
	if got, want := value(merfolk, nil), w.Power+w.Toughness; got != want {
		t.Errorf("a Merfolk before combat: %v, want one counter, %v", got, want)
	}
	if got := value(&protocol.CardView{TypeLine: "Creature — Human Wizard", Power: 1, Toughness: 1}, nil); got != 0 {
		t.Errorf("a Human: %v, want 0", got)
	}
	if got := value(&protocol.CardView{TypeLine: "Artifact — Equipment"}, nil); got != 0 {
		t.Errorf("an Equipment: %v, want 0", got)
	}
	if got := value(merfolk, func(v *protocol.GameView) {
		v.Turn.Step, v.Turn.Phase, v.Turn.Upcoming = "postcombat_main", "postcombat_main", nil
	}); got != 0 {
		t.Errorf("after combat: %v, want 0", got)
	}
}
