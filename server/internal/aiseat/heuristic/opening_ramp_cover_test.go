package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// openingRampCoverHand is #6768's seed 123048 (boros-voltron, one
// mulligan, a six-card keep): Mountain, Plains, Mountain, Boros Garrison,
// Sol Ring, Sword of Vengeance and Swords to Plowshares.
func openingRampCoverHand() []protocol.CardView {
	garrison := land(cardID(4), 0)
	garrison.Name, garrison.TypeLine = "Boros Garrison", "Land"
	garrison.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{R}{W}"}}
	swords := spell(cardID(7), 0, "Swords to Plowshares", "{W}")
	swords.TargetMode = "creature"
	answers := []string{"remove"}
	swords.Purpose = &protocol.PurposeView{Answers: &answers}
	return []protocol.CardView{
		basic(cardID(1), "Mountain", "{R}"),
		basic(cardID(2), "Plains", "{W}"),
		basic(cardID(3), "Mountain", "{R}"),
		garrison,
		rock(cardID(5), 0, "Sol Ring", "{1}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}"}),
		typed(cardID(6), "Sword of Vengeance", "{3}", "Artifact — Equipment", 0, 0),
		swords,
	}
}

func bottomRampCover(t *testing.T, on bool) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.OpeningRampCoversLand = on
	in := bottomInput(t, openingRampCoverHand())
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// #6768 (Config.OpeningRampCoversLand): Sol Ring is the keep's fourth
// land, so a Mountain goes to the bottom and Swords to Plowshares, the
// hand's only answer, stays. Without the switch the fourth land keeps a
// land drop's floor and Swords goes.
func TestOpeningRampCoversTheFourthLand(t *testing.T) {
	if got := bottomRampCover(t, false); got != "bottom Swords to Plowshares" {
		t.Fatalf("off: chose %q, want Swords (the window as it was)", got)
	}
	if got := bottomRampCover(t, true); got != "bottom Mountain" {
		t.Errorf("on: chose %q, want a Mountain", got)
	}
}

// With no ramp kept, four lands in a six-card keep are the wanted count
// and a spell goes, as before.
func TestOpeningWithoutRampKeepsFourLands(t *testing.T) {
	hand := openingRampCoverHand()
	hand[4] = typed(cardID(5), "Bear", "{1}{W}", "Creature — Bear", 2, 2)
	cfg := heuristic.DefaultConfig()
	in := bottomInput(t, hand)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "bottom Mountain" || got == "bottom Plains" || got == "bottom Boros Garrison" {
		t.Errorf("chose %q, want a spell on the bottom with no ramp kept", got)
	}
}

func TestOpeningRampCoversLandIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().OpeningRampCoversLand || !heuristic.DefaultConfig().OpeningRampCoversLand {
		t.Error("OpeningRampCoversLand: want on in DefaultConfig and off in BaselineConfig")
	}
}
