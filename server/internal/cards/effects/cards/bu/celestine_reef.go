package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Celestine Reef — Plane — Luvion (Planechase Anthology, S82 GAP8 seam
// S8-07, #6479):
//
//	"Creatures without flying or islandwalk can't attack.
//	 Whenever chaos ensues, until a player planeswalks, you can't lose the
//	 game and your opponents can't win the game."
//
// A plane (ADR 0216 §6). The static is Moat's layer-6 restriction widened
// by islandwalk, read through the layered view so a granted flying or
// islandwalk counts. The chaos ability grants its planar controller
// Platinum Angel's two gates with the duration "until a player planeswalks"
// (CR 901.11, game.UntilAPlayerPlaneswalks): the next planeswalk by anyone
// ends them, whether or not it leaves this plane.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2979597d-c3cc-4585-a9b7-7fa15641b030",
		Name:         "Celestine Reef",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Creatures without flying or islandwalk can't attack.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && !game.HasKeyword(target, "flying") && !game.HasKeyword(target, "islandwalk")
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Celestine Reef — until a player planeswalks, you can't lose the game and your opponents can't win the game",
				func(g *game.Game, item *game.StackItem) error {
					for _, gate := range effects.YouCantLoseOpponentsCantWin() {
						g.GrantGameEndGateForEffect(item.Controller, gate,
							"Celestine Reef — until a player planeswalks", item.SourceCardID, effects.DurationUntilAPlayerPlaneswalks())
					}
					return nil
				}),
		},
	})
}
