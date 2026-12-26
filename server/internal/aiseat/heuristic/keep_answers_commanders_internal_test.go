package heuristic

import (
	"strings"
	"testing"
)

// #8399: an answer set aside for each opposing commander not yet cast.

const pos8399 = "judged-6d071756-338-s2"

// TestAnswersWaitForUncastCommanders pins judged85's round-3 window: with
// Anguished Unmaking and Swords to Plowshares in hand and three opposing
// commanders never cast, the bot passes rather than exile an idle
// Chitterspitter. With the switch off it spends Unmaking there.
func TestAnswersWaitForUncastCommanders(t *testing.T) {
	in := loadStrengthPosition(t, pos8399)
	st := NewWithConfig(DefaultConfig()).newState(in)
	if n := st.uncastOpposingCommanders(); n != 3 {
		t.Fatalf("uncast opposing commanders = %d, want 3", n)
	}
	if got := chosenLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("on: chose %q, want a pass", got)
	}
	off := DefaultConfig()
	off.KeepAnswersForCommanders = false
	if got := chosenLabel(t, off, in); !strings.HasSuffix(got, "targeting Chitterspitter") {
		t.Errorf("off: chose %q, want the old exile of Chitterspitter", got)
	}
}

// TestAnswersStillMeetARealThreat: the same window with Chitterspitter
// made a Sheoldred-sized 6/6 creature. The bar is never above
// KeepAnswerThreat, so the answer is not kept for the commanders. (The
// cast still waits for an opponent's turn, #6596's hold of instant
// removal at a creature that clears no attack.)
func TestAnswersStillMeetARealThreat(t *testing.T) {
	in := loadStrengthPosition(t, pos8399)
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Chitterspitter" {
			continue
		}
		found = true
		c.TypeLine = "Legendary Creature — Phyrexian Praetor"
		c.Power, c.Toughness = 6, 6
		c.AbilityRows = nil
	}
	if !found {
		t.Fatal("no Chitterspitter on the battlefield")
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for id, c := range st.bf {
		if c.Name == "Chitterspitter" {
			if v := st.cardTargetValue(DefaultConfig(), id); v < keepAnswerThreat {
				t.Fatalf("the 6/6 is priced %.2f, want at least %.2f", v, keepAnswerThreat)
			}
		}
	}
	none := func(string) bool { return false }
	for _, m := range in.Moves {
		if strings.HasSuffix(m.Label, "targeting Chitterspitter") && p.keepsAnswer(st, m, none) {
			t.Errorf("%q is kept for the commanders, want it free to go", m.Label)
		}
	}
	if got := chosenLabel(t, DefaultConfig(), in); strings.Contains(got, "Sol Ring") {
		t.Errorf("chose %q, want no answer spent on a Sol Ring", got)
	}
}

// TestKeepAnswersForCommandersDefaults: on by default, off in the baseline.
func TestKeepAnswersForCommandersDefaults(t *testing.T) {
	if !DefaultConfig().KeepAnswersForCommanders || BaselineConfig().KeepAnswersForCommanders {
		t.Error("want KeepAnswersForCommanders on in DefaultConfig, off in BaselineConfig")
	}
}
