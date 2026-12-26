package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// top_of_library_play_test.go — #8393: a permanent that lets the bot play
// from the top of its library is priced by the cards it will play there.

func topPlayArtifact(id, name, cost string, tp protocol.TopOfLibraryPlayView) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Artifact"
	c.Purpose = &protocol.PurposeView{TopOfLibraryPlay: &tp}
	return c
}

func mysticForge(id string) protocol.CardView {
	return topPlayArtifact(id, "Mystic Forge", "{4}", protocol.TopOfLibraryPlayView{Spells: true, Types: "artifact colorless"})
}

func noTopPlay() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceTopOfLibraryPlay = false
	return c
}

func TestTopOfLibraryPlaySwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceTopOfLibraryPlay || !heuristic.DefaultConfig().PriceTopOfLibraryPlay {
		t.Error("want PriceTopOfLibraryPlay on in DefaultConfig and off in BaselineConfig")
	}
}

// The data102 window: Mystic Forge in a hand of colourless Eldrazi
// (m3c-eldrazi-incursion) is priced above a vanilla 4-mana artifact, and
// with the switch off it is the same price.
func TestMysticForgeIsPricedByItsTopCasts(t *testing.T) {
	forge := mysticForge(cardID(1))
	hedron := spell(cardID(2), 0, "Vanilla Rock", "{4}")
	hedron.TypeLine = "Artifact"
	hand := []protocol.CardView{forge, hedron}
	for i := range 4 {
		e := creature(cardID(3+i), 0, "Eldrazi Drone", 3, 3)
		e.ManaCost = "{3}"
		hand = append(hand, e)
	}
	on, off := engineRank(t, heuristic.DefaultConfig(), hand), engineRank(t, noTopPlay(), hand)
	if !near(off[0], off[1]) {
		t.Fatalf("setup: with the switch off, Forge %.2f and the vanilla rock %.2f should price alike", off[0], off[1])
	}
	if on[0] <= on[1]+0.5 {
		t.Errorf("Mystic Forge %.2f, the vanilla rock %.2f: want the Forge clearly above", on[0], on[1])
	}

	// In a hand of coloured cards it is worth less: few of them are
	// colourless or artifacts.
	coloured := []protocol.CardView{forge, hedron}
	for i := range 4 {
		c := creature(cardID(3+i), 0, "Grizzly Bears", 2, 2)
		c.ManaCost, c.Colors = "{1}{G}", []string{"G"}
		coloured = append(coloured, c)
	}
	if c := engineRank(t, heuristic.DefaultConfig(), coloured); c[0]-c[1] >= on[0]-on[1] {
		t.Errorf("Forge's lead in a green hand %.2f, want below its lead among Eldrazi %.2f", c[0]-c[1], on[0]-on[1])
	}
}

// Future Sight plays every card from the top: about a card a turn over the
// window, above a flat enchantment of the same cost.
func TestFutureSightIsPricedAboveAFlatPermanent(t *testing.T) {
	sight := topPlayArtifact(cardID(1), "Future Sight", "{2}{U}{U}{U}", protocol.TopOfLibraryPlayView{Lands: true, Spells: true})
	sight.TypeLine = "Enchantment"
	flat := spell(cardID(2), 0, "Flat Enchantment", "{2}{U}{U}{U}")
	flat.TypeLine = "Enchantment"
	hand := []protocol.CardView{sight, flat}
	cfg := heuristic.DefaultConfig()
	on, off := engineRank(t, cfg, hand), engineRank(t, noTopPlay(), hand)
	if want := 2 * cfg.Weights.Hand; !near(on[0]-off[0], want) {
		t.Errorf("Future Sight adds %.2f, want %.2f (the top card, two turns)", on[0]-off[0], want)
	}
	if on[0] <= on[1] {
		t.Errorf("Future Sight %.2f, a flat enchantment %.2f", on[0], on[1])
	}
}

// A second Mystic Forge opens nothing the first does not.
func TestASecondMysticForgeAddsNothing(t *testing.T) {
	hand := []protocol.CardView{mysticForge(cardID(1))}
	on := engineRank(t, heuristic.DefaultConfig(), hand, mysticForge(cardID(9)))
	off := engineRank(t, noTopPlay(), hand, mysticForge(cardID(9)))
	if !near(on[0], off[0]) {
		t.Errorf("a second Forge %.2f, want %.2f", on[0], off[0])
	}
}
