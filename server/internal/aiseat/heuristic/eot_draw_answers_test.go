package heuristic

import (
	"context"
	"strings"
	"testing"
)

// decideFixture is the label and reason of cfg's decision in a recorded
// window.
func decideFixture(t *testing.T, cfg Config, path string) (string, string) {
	t.Helper()
	in := loadTestdataInput(t, path)
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label, d.Reason
}

// #9911, seed 28510104 turn 6: mono-blue-artifacts on seven open lands, its
// land played, with Fact or Fiction and Aetherize in hand. Fact or Fiction
// now leaves three, which is the spare-mana reason to draw now, and strands
// Aetherize through the opponents' turns.
func TestADrawLeavingSpareManaKeepsAetherizeUp(t *testing.T) {
	const fixture = "testdata/9911-fact-or-fiction-under-aetherize.json.gz"
	got, why := decideFixture(t, DefaultConfig(), fixture)
	if got != "Pass priority" || !strings.HasPrefix(why, "hold for the end step before my turn: Cast Fact or Fiction") {
		t.Errorf("chose %q (%s), want Fact or Fiction held for the end step", got, why)
	}
	off := DefaultConfig()
	off.EndStepDrawKeepsAnswers = false
	if got, why := decideFixture(t, off, fixture); got != "Cast Fact or Fiction" {
		t.Errorf("switch off: chose %q (%s), want the cast the game made", got, why)
	}
}

// #9911, seed 28510102 turn 14: esper-control at 5 life, five lands open and
// none in hand, so the land drop was its reason to draw now. Fact or
// Fiction would leave one land, below Aetherize, Go for the Throat,
// Counterspell and Mortify.
func TestADrawForTheLandDropKeepsTheAnswersUp(t *testing.T) {
	const fixture = "testdata/9911-fact-or-fiction-at-five-life.json.gz"
	got, why := decideFixture(t, DefaultConfig(), fixture)
	if strings.HasPrefix(got, "Cast Fact or Fiction") {
		t.Errorf("chose %q (%s), want Fact or Fiction held", got, why)
	}
	off := DefaultConfig()
	off.EndStepDrawKeepsAnswers = false
	if got, why := decideFixture(t, off, fixture); got != "Cast Fact or Fiction" {
		t.Errorf("switch off: chose %q (%s), want the cast the game made", got, why)
	}
}

// A draw instant in hand is no answer to keep: the end step casts the two
// together or neither.
func TestHeldDrawCardIsNoAnswer(t *testing.T) {
	in := loadTestdataInput(t, "testdata/9911-fact-or-fiction-under-aetherize.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		switch c.Name {
		case "Fact or Fiction":
			if !heldDrawCard(c) {
				t.Error("Fact or Fiction: want a held draw card")
			}
		case "Aetherize":
			if heldDrawCard(c) {
				t.Error("Aetherize: want no held draw card")
			}
		}
	}
}

func TestEndStepDrawKeepsAnswersDefaults(t *testing.T) {
	if !DefaultConfig().EndStepDrawKeepsAnswers || BaselineConfig().EndStepDrawKeepsAnswers {
		t.Error("EndStepDrawKeepsAnswers: want on in DefaultConfig, off in BaselineConfig")
	}
}
