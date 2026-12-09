package effects

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_11_helpers.go — S82 GAP11 seam S11-11 (#6479).

// AddKindredOfType is a layer-4 Apply for "... are Kindred <type>s in
// addition to their other types" (The Goblin Mastermind): it adds the kindred
// card type (CR 205.2a, 308.1) and the creature type, each once, and keeps
// every type and subtype the object has.
func AddKindredOfType(creatureType string) func(*game.Characteristic, *game.Card, *game.Game, *game.Card) {
	return func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
		if !kindredListHas(c.Types, "Kindred") {
			c.Types = append(slices.Clip(c.Types), "Kindred")
		}
		if !c.AllCreatureTypes && !kindredListHas(c.Subtypes, creatureType) {
			c.Subtypes = append(slices.Clip(c.Subtypes), creatureType)
		}
	}
}

func kindredListHas(list []string, s string) bool {
	for _, t := range list {
		if strings.EqualFold(t, s) {
			return true
		}
	}
	return false
}
