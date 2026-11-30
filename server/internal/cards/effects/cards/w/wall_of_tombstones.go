package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Tombstones — Creature — Wall {1}{B}, 0/1 (Legends, S82 OLD batch 875, #5639):
//
//	"Defender
//	 At the beginning of your upkeep, this creature's base toughness becomes equal to 1
//	 plus the number of creature cards in your graveyard. (This effect lasts
//	 indefinitely.)"
//
// A layer-7b base-toughness effect (CR 613.4b) with no end, pinned to this object (CR 400.7):
// each upkeep makes a new one, which replaces the last by timestamp. The count is read as the
// ability resolves.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2412a8a2-d028-44f1-8979-add9ec953759",
		Name:            "Wall of Tombstones",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Wall of Tombstones — its base toughness becomes 1 plus the number of creature cards in your graveyard",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					n := len(effects.GraveyardCardIDs(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsCreature() }))
					return effects.ScopedEffectFor{
						Target:   item.SourceCardID,
						Mods:     []game.Mod{game.SetBaseToughnessMod(1 + n)},
						Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
						Label:    "Wall of Tombstones — base toughness",
					}.Apply(ctx)
				}),
		},
	})
}
