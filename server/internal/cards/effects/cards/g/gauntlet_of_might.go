package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gauntlet of Might — Artifact {4} (Limited Edition Alpha, S82 OLD batch 903,
// #5642):
//
//	"Red creatures get +1/+1.
//	 Whenever a Mountain is tapped for mana, its controller adds an additional
//	 {R}."
//
// Bad Moon's colour anthem over every red creature, whoever controls it, and
// Gauntlet of Power's triggered mana ability (CR 605.1b) narrowed to a Mountain
// (the land type as it was when it produced, so Urborg-style type changes count)
// and fixed at {R}. The extra mana goes to the player whose pool the land's mana
// landed in, "its controller".
//
// No simplification.
func init() {
	isMountain := effects.MatchLandSubtype("Mountain")
	trigger := effects.WheneverAPlayerTapsALandForMana(
		"Gauntlet of Might — add an additional {R}",
		effects.AddsFixedMana("{R}"))
	anyLand := trigger.AppliesTo
	trigger.AppliesTo = func(prod game.ManaProduced, source *game.Card, g *game.Game) bool {
		return anyLand(prod, source, g) && isMountain(game.ThroughTextOf(source, prod.Source))
	}
	effects.Register(effects.Spec{
		OracleID:     "d38ad188-515e-4865-a0ed-5d0fd4c7b453",
		Name:         "Gauntlet of Might",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.HasColor(source.TextColor("R"))
			}, 1, 1),
		},
		ManaTriggers: []game.ManaTrigger{trigger},
	})
}
