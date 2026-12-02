package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myr Landshaper — Artifact Creature — Myr {3}, 1/1 (Darksteel, S82 OLD gap
// batch d065, #5605):
//
//	"{T}: Target land becomes an artifact in addition to its other types until
//	 end of turn."
//
// BecomeCreatureUntilEOT with only the Artifact type added and no set power or
// toughness (Mishra's Groundbreaker's animation without the creature type): a
// layer-4 record pinned to the land object until end of turn (CR 611.2a, 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7432fbe1-dce6-4b3c-a6b4-764f4612a6b6",
		Name:         "Myr Landshaper",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target land becomes an artifact in addition to its other types until end of turn.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.BecomeCreatureUntilEOT{
					Target: id,
					Types:  []string{"Artifact"},
					Label:  "Myr Landshaper — becomes an artifact",
				}.Apply(ctx)
			},
		}},
	})
}
