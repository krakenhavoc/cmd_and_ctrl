package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8831: Dinosaur Egg declares the discover its death gives, so the bot
// prices a kill of it less that card (heuristic/victim_cards.go).
func TestDinosaurEggDeclaresItsDiscover(t *testing.T) {
	s, ok := effects.Lookup("ac4d5a97-6177-4eac-b0f2-cf10531ad879")
	if !ok || s.Name != "Dinosaur Egg" {
		t.Fatal("Dinosaur Egg is not in the catalog")
	}
	for _, r := range s.Triggered {
		if r.Dies && r.Purpose.Fires == game.FiresSelfDies && r.Purpose.DiscoverCounted == game.DiscoverCountSourceToughness && r.OptionalPrompt != nil {
			return
		}
	}
	t.Error("no optional dies row declares Fires self_dies and DiscoverCounted source_toughness")
}

// A counted discover is legal on a self_dies row only, and not beside a
// printed one.
func TestDiscoverCountedIsRefusedElsewhere(t *testing.T) {
	for name, p := range map[string]game.Purpose{
		"on an attack row":     {Fires: game.FiresSelfAttacks, DiscoverCounted: game.DiscoverCountSourceToughness},
		"beside Discover":      {Fires: game.FiresSelfDies, Discover: 3, DiscoverCounted: game.DiscoverCountSourceToughness},
		"an unknown count":     {Fires: game.FiresSelfDies, DiscoverCounted: "hand"},
		"a printed attack one": {Fires: game.FiresSelfAttacks, Discover: 3},
	} {
		if msg := effectstest.Refusal(func() {
			effects.CheckPurpose("Test Card", "test", effects.PurposeOnTriggered, p)
		}); msg == "" {
			t.Errorf("%s: accepted", name)
		}
	}
}
