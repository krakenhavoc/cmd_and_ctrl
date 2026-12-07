package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Ash Lizard — {4}{R}{G} Legendary Creature — Lizard Warrior 5/5
// (Unknown Event, GAP8 batch g010, #6479):
//
//	"Other Lizards, Treefolk, And Warriors you control get +2/+2.
//	 Whenever The Ash Lizard attacks, create a token that's a copy of one
//	 of the following cards at random: Ash Zealot; Bog-Strider Ash; Grotag
//	 ThrASHer; Seedguide Ash; Unstoppable Ash; ViASHino Warrior."
//
// The lord clause is the tribal anthem over the three types. The attack
// trigger draws one of the six cards from the keyed pick stream and creates a
// token copy of its catalog template (CR 707.2, seam S8-03 / f275's
// CreateTokenCopyOfRandomOneOf): every one is a catalog card, so the token's
// abilities work. "Grotag ThrASHer" and "ViASHino Warrior" are Grotag
// Thrasher and Viashino Warrior spelled for the joke. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70565641-15db-49e8-91e7-d2772052a155",
		Name:         "The Ash Lizard",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Lizard", "Treefolk", "Warrior"}, Others: true, YoursOnly: true}, 2, 2),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Ash Lizard — create a token that's a copy of one of six Ash cards at random",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"ab9f03b4-eb67-4709-904d-abf4d491f0ee", // Ash Zealot
						"e3d4dd61-d646-449c-84f4-0ff927ca6b0a", // Bog-Strider Ash
						"fcfe4750-5311-45d2-8d8e-7b71e69368a2", // Grotag Thrasher
						"7ff007cb-c994-4643-a6d4-c58e030514e1", // Seedguide Ash
						"4c0fa2f9-721e-45ac-ad74-68ad2523c658", // Unstoppable Ash
						"f46e06e2-1658-4bec-b94e-91935cc667fb", // Viashino Warrior
					})
				}),
		},
	})
}
