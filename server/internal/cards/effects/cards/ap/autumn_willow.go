package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Autumn Willow — Legendary Creature — Avatar {4}{G}{G}, 4/4 (Homelands,
// S82 seam per-player-shroud-waiver, #5458, #5635):
//
//	"Shroud
//	 {G}: Until end of turn, Autumn Willow can be the target of spells and
//	 abilities controlled by target player as though it didn't have shroud."
//
// Shroud is printed (CR 702.18a). The {G} ability registers a timed record
// over this object (game.WaiveShroudForPlayerMod) naming the target player:
// until end of turn, that player's spells and abilities may target the
// Willow as though it didn't have shroud, and every other player's are still
// refused. The Willow keeps shroud throughout; the waiver is read by the
// targeting gate at announcement (CR 601.2c) and on resolution (CR 608.2b).
// A Willow that left and came back is a new object the record does not
// cover (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c8c868f8-19a5-4cc5-b769-aa382f7b97ad",
		Name:            "Autumn Willow",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shroud"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}: Until end of turn, Autumn Willow can be the target of spells and abilities controlled by target player as though it didn't have shroud.",
			Cost:    effects.ManaCost("{G}"),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range item.Targets {
					if t.Kind != game.TargetPlayer || !ctx.IsTargetLegal(t) {
						continue
					}
					return effects.UntilEndOfTurn(ctx, item.SourceCardID, nil, "Autumn Willow — targetable as though it didn't have shroud",
						game.WaiveShroudForPlayerMod(t.ID))
				}
				return nil
			},
		}},
	})
}
