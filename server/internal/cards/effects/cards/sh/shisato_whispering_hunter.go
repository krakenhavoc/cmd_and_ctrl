package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shisato, Whispering Hunter — Legendary Creature — Snake Warrior {3}{G}, 2/2
// (Champions of Kamigawa, #5603):
//
//	"At the beginning of your upkeep, sacrifice a Snake.
//	 Whenever Shisato deals combat damage to a player, that player skips
//	 their next untap step."
//
// The upkeep sacrifice is mandatory and any Snake you control may be picked,
// Shisato included (Ruinous Minotaur's choice). The damaged player is the
// combat-damage event's target; Brine Elemental's skip.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8658cd14-6826-4308-b6ce-fcfd8f2e17ed",
		Name:         "Shisato, Whispering Hunter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Shisato, Whispering Hunter — sacrifice a Snake", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				var snakes []uuid.UUID
				for _, c := range effects.MatchingBattlefield(ctx, effects.Subtype(ctx.TextSubtype("Snake"))) {
					if c.Controller == ctx.Controller() {
						snakes = append(snakes, c.InstanceID)
					}
				}
				if len(snakes) == 0 {
					return nil
				}
				return effects.SacrificeChoice{
					Player:     ctx.Controller(),
					Candidates: snakes,
					Question:   "Shisato, Whispering Hunter — sacrifice a Snake",
				}.Apply(ctx)
			}),
			effects.WheneverThisDealsCombatDamageToAPlayer("Shisato, Whispering Hunter — that player skips their next untap step",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := ctx.Trigger().Event.Target
					g.SkipNextStepForEffect(player, game.StepUntap, ctx.Source(), "Shisato, Whispering Hunter — that player skips their next untap step")
					return nil
				}),
		},
	})
}
