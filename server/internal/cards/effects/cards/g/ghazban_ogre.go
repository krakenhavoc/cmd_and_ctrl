package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghazbán Ogre — Creature — Ogre {G}, 2/2 (Arabian Nights, S82 OLD batch 892,
// #5641):
//
//	"At the beginning of your upkeep, if a player has more life than each other
//	 player, the player with the most life gains control of this creature."
//
// An intervening "if" (CR 603.4), checked as the upkeep begins and again as the
// trigger resolves: exactly one player has the highest life total. That player
// gains control of the Ogre with no stated duration (CR 611.2a), a control
// change that lasts until the Ogre leaves or someone else takes it. When the
// leader already controls the Ogre nothing changes.
//
// No simplification.
func init() {
	const label = "Ghazbán Ogre — the player with the most life gains control of it"
	effects.Register(effects.Spec{
		OracleID:     "d361bdd4-afb8-493d-9091-ebe22f215834",
		Name:         "Ghazbán Ogre",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfPlayers("a player has more life than each other player",
				effects.PlayerReads{effects.LifeAny(game.FootprintEachPlayer)},
				func(g *game.Game, _ uuid.UUID) bool { _, ok := effects.OldB892PlayerWithMostLife(g); return ok },
				effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
					winner, ok := effects.OldB892PlayerWithMostLife(g)
					if !ok {
						return nil
					}
					ctx := effects.NewContext(g, item)
					if ctx.IsNewSourceObject(item.SourceCardID) || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					if c, found := g.LookupCardForEffect(item.SourceCardID); !found || c.Controller == winner {
						return nil
					}
					return effects.GainControl{Target: item.SourceCardID, Controller: winner, Duration: game.IndefiniteDuration(), Label: label}.Apply(ctx)
				})),
		},
	})
}
