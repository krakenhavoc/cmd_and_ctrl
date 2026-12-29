package heuristic

import (
	"strings"
	"testing"
)

// #10078 (judged135, seed 13510102): at 7 life and then at 3, with
// Panoptic Projektor out, the bot turned Ashcloud Phoenix face up at
// +4.05. Its turn-up trigger deals 2 damage to each player and the
// Projektor makes it trigger twice, so the second flip killed it. Both
// windows are the strength positions, as the decision log recorded them
// with the card's FaceUp purpose on the view.
func TestAshcloudPhoenixIsNotTurnedUpIntoItsOwnDeath(t *testing.T) {
	for _, tc := range []struct {
		path string
		life int
	}{
		{"../suite/testdata/strength/judged-2d87e9f5-795-s1.json.gz", 7},
		{"../suite/testdata/strength/judged-2d87e9f5-858-s1.json.gz", 3},
	} {
		in := loadTestdataInput(t, tc.path)
		if got := decideLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Turn face up") {
			t.Errorf("at %d life, switch on: chose %q, want to keep the Phoenix face down", tc.life, got)
		}
		off := DefaultConfig()
		off.PriceFaceUpSelfDamage = false
		if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Turn face up") {
			t.Errorf("at %d life, switch off: chose %q, want the logged flip", tc.life, got)
		}
	}
}

// The rider's arithmetic: the trigger counts once more for each doubler
// the bot controls, a flip that takes the bot to 0 is charged
// LethalBonus, and at a healthy life total the flip keeps a price above
// zero.
func TestFaceUpSelfDamageValue(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-2d87e9f5-858-s1.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if got := st.turnedFaceUpTriggers(); got != 2 {
		t.Fatalf("turnedFaceUpTriggers = %d with one Projektor, want 2", got)
	}
	if v := p.faceUpSelfDamageValue(st, 2); v > -p.cfg.LethalBonus {
		t.Errorf("4 damage at 3 life is worth %.2f, want at most -LethalBonus (%.2f)", v, -p.cfg.LethalBonus)
	}
	st.myEval.Life = 40
	st.evals[st.me].Life = 40
	if v := p.faceUpSelfDamageValue(st, 2); v < -1 {
		t.Errorf("4 damage at 40 life is worth %.2f, want a small charge", v)
	}
	off := NewWithConfig(func() Config { c := DefaultConfig(); c.PriceFaceUpSelfDamage = false; return c }())
	if v := off.faceUpSelfDamageValue(st, 2); v != 0 {
		t.Errorf("switch off: %.2f, want 0", v)
	}
}
