package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_lands_no_commander_test.go is Config.OpeningLandsWithoutCommander
// (#3615 bot267): a London keep of six with no commander wants three
// lands, so a fourth land goes to the bottom before a cheap spell.

func bottomNoCommander(t *testing.T, on, withCommander bool, hand []protocol.CardView) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.OpeningLandsWithoutCommander = on
	in := bottomInputSeat(t, hand, withCommander)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Seed 268009 (standard-goblin-rush, 1v1, one mulligan): four
// Mountains, Boltwave, Searslicer Goblin and Courageous Goblin. The bot
// bottomed Boltwave and kept four lands with two two-drops.
func goblinRushFourLands() []protocol.CardView {
	return []protocol.CardView{
		basic(cardID(1), "Mountain", "{R}"),
		sorcery(cardID(2), 0, "Boltwave", "{R}", nil),
		typed(cardID(3), "Searslicer Goblin", "{1}{R}", "Creature — Goblin Warrior", 2, 1),
		typed(cardID(4), "Courageous Goblin", "{1}{R}", "Creature — Goblin Warrior", 2, 2),
		basic(cardID(5), "Mountain", "{R}"),
		basic(cardID(6), "Mountain", "{R}"),
		basic(cardID(7), "Mountain", "{R}"),
	}
}

// Seed 269023 (standard-overgrowth, 1v1, one mulligan): Cackling
// Prowler, four Forests, Dwynen's Elite and Mossborn Hydra. Prowler
// costs four, so the fourth Forest keeps its half price and the pick is
// left to the spells' prices.
func overgrowthFourLands() []protocol.CardView {
	return []protocol.CardView{
		typed(cardID(1), "Cackling Prowler", "{3}{G}", "Creature — Hyena Rogue", 4, 3),
		basic(cardID(2), "Forest", "{G}"),
		basic(cardID(3), "Forest", "{G}"),
		basic(cardID(4), "Forest", "{G}"),
		basic(cardID(5), "Forest", "{G}"),
		typed(cardID(6), "Dwynen's Elite", "{1}{G}", "Creature — Elf Warrior", 2, 2),
		typed(cardID(7), "Mossborn Hydra", "{2}{G}", "Creature — Elemental Hydra", 0, 0),
	}
}

func TestOpeningWithoutCommanderBottomsTheFourthLand(t *testing.T) {
	if got := bottomNoCommander(t, true, false, goblinRushFourLands()); got != "bottom Mountain" {
		t.Errorf("on, no commander: chose %q, want a Mountain on the bottom", got)
	}
	if got := bottomNoCommander(t, false, false, goblinRushFourLands()); got != "bottom Boltwave" {
		t.Errorf("off: chose %q, want Boltwave on the bottom (the window as it was)", got)
	}
}

// A kept spell that costs four keeps the fourth land at half price, as
// in a Commander keep.
func TestOpeningWithoutCommanderKeepsTheFourthLandForAFourDrop(t *testing.T) {
	if got := bottomNoCommander(t, true, false, overgrowthFourLands()); got == "bottom Forest" || got == "bottom Cackling Prowler" {
		t.Errorf("chose %q, want the four-drop and its fourth land kept", got)
	}
}

// A Commander seat still keeps its fourth land for the commander.
func TestOpeningWithCommanderKeepsFourLands(t *testing.T) {
	for name, hand := range map[string]func() []protocol.CardView{
		"goblin rush": goblinRushFourLands,
		"overgrowth":  overgrowthFourLands,
	} {
		t.Run(name, func(t *testing.T) {
			if got := bottomNoCommander(t, true, true, hand()); got == "bottom Mountain" || got == "bottom Forest" {
				t.Errorf("commander: chose %q, want a spell on the bottom", got)
			}
		})
	}
}

// Five lands in a keep of six with no commander still sheds a land, and
// three lands beside three spells keeps all three.
func TestOpeningWithoutCommanderKeepsThreeLands(t *testing.T) {
	hand := goblinRushFourLands()
	hand[4] = typed(cardID(5), "Viashino Pyromancer", "{1}{R}", "Creature — Human Wizard", 2, 1)
	if got := bottomNoCommander(t, true, false, hand); got == "bottom Mountain" {
		t.Errorf("chose %q, want a spell on the bottom with three lands", got)
	}
}

func TestOpeningLandsWithoutCommanderIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().OpeningLandsWithoutCommander || !heuristic.DefaultConfig().OpeningLandsWithoutCommander {
		t.Error("OpeningLandsWithoutCommander: want on in DefaultConfig and off in BaselineConfig")
	}
}
