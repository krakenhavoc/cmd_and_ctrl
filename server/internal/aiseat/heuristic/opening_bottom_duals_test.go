package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_bottom_duals_test.go is Config.OpeningBottomKeepsDuals
// (bot312): when the London mulligan's bottom pick must put a land on
// the bottom and the lands tie on price, the land that goes is one that
// makes fewer colours, so a dual is kept over a basic another land
// already duplicates.

func bottomDuals(t *testing.T, on bool, hand []protocol.CardView) string {
	t.Helper()
	return bottomDualsSeat(t, on, hand, true)
}

func bottomDualsSeat(t *testing.T, on bool, hand []protocol.CardView, withCommander bool) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.OpeningBottomKeepsDuals = on
	in := bottomInputSeat(t, hand, withCommander)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Seed 31200302, seat 3 (blc-squirreled-away, two mulligans taken):
// Plaguecrafter, Woodland Cemetery, Forest, Eldrazi Confluence, Swamp,
// Festering Thicket and Forest, one card to the bottom. Five lands are
// one too many for a six-card keep, and every land priced the same, so
// the first, Woodland Cemetery, went to the bottom over a second Forest.
func golgariFiveLands() []protocol.CardView {
	thicket := dual(cardID(6), "Festering Thicket", "{B|G}")
	thicket.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	cemetery := dual(cardID(2), "Woodland Cemetery", "{B|G}")
	cemetery.Purpose = &protocol.PurposeView{LandEntryUnlessLandTypes: "Swamp Forest"}
	return []protocol.CardView{
		typed(cardID(1), "Plaguecrafter", "{2}{B}", "Creature — Human Shaman", 3, 2),
		cemetery,
		basic(cardID(3), "Forest", "{G}"),
		sorcery(cardID(4), 0, "Eldrazi Confluence", "{2}{C}{C}", nil),
		basic(cardID(5), "Swamp", "{B}"),
		thicket,
		basic(cardID(7), "Forest", "{G}"),
	}
}

func TestOpeningBottomKeepsTheDualOverABasic(t *testing.T) {
	if got := bottomDuals(t, true, golgariFiveLands()); got != "bottom Forest" {
		t.Errorf("on: chose %q, want a Forest on the bottom (the dual makes both colours)", got)
	}
	if got := bottomDuals(t, false, golgariFiveLands()); got != "bottom Woodland Cemetery" {
		t.Errorf("off: chose %q, want Woodland Cemetery (the window as it was)", got)
	}
}

// The tie-break only breaks ties: a keep short of a colour still keeps
// the land of that colour, and a spell still goes before a wanted land.
func TestOpeningBottomKeepsDualsLeavesOtherPicks(t *testing.T) {
	for _, on := range []bool{true, false} {
		if got := bottomDualsSeat(t, on, borosWhiteSpellsRedLands(), false); got != "bottom Mountain" {
			t.Errorf("white spells, on=%v: chose %q, want a Mountain on the bottom", on, got)
		}
		hand := []protocol.CardView{
			typed(cardID(1), "Bear", "{1}{G}", "Creature — Bear", 2, 2),
			basic(cardID(2), "Swamp", "{B}"),
			basic(cardID(3), "Forest", "{G}"),
			basic(cardID(4), "Forest", "{G}"),
			typed(cardID(5), "Vampire", "{2}{B}", "Creature — Vampire", 3, 2),
			basic(cardID(6), "Forest", "{G}"),
			basic(cardID(7), "Forest", "{G}"),
		}
		if got := bottomDuals(t, on, hand); got != "bottom Forest" {
			t.Errorf("surplus Forest, on=%v: chose %q, want a Forest", on, got)
		}
	}
}

func TestOpeningBottomKeepsDualsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().OpeningBottomKeepsDuals || !heuristic.DefaultConfig().OpeningBottomKeepsDuals {
		t.Error("OpeningBottomKeepsDuals: want on in DefaultConfig and off in BaselineConfig")
	}
}
