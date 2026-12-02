package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glass Asp — Creature — Snake {1}{G}{G}, 2/1 (Time Spiral, S82 OLD gap batch
// d096, #5596):
//
//	"Whenever this creature deals combat damage to a player, that player loses
//	 2 life at the beginning of their next draw step unless they pay {2} before
//	 that step."
//
// Sabertooth Cobra's delayed trigger (#6220) carrying the payment, at that
// player's next draw step instead of their upkeep: they may pay {2} any time
// they have priority until that step begins, and paying removes it. One
// trigger for each combat damage event that names a player.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "22abc3e8-49bb-475a-8248-0ce85274913c",
		Name:         "Glass Asp",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
				"Glass Asp — that player loses 2 life at the beginning of their next draw step unless they pay {2}",
				func(g *game.Game, item *game.StackItem) error {
					victim := item.Trigger.Event.Target
					if p := g.PlayerByIDForEffect(victim); p == nil || p.Eliminated {
						return nil
					}
					return effects.ScheduleDelayedTrigger{
						Label:       "Glass Asp — lose 2 life unless they pay {2}",
						At:          game.StepDraw,
						TurnOf:      victim,
						Body:        glassAspLoseLife,
						Params:      game.EffectParams{Player: victim},
						PayToCancel: &game.PayToCancel{Player: victim, Cost: "{2}"},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// glassAspLoseLife is the delayed trigger: the player loses 2 life. An on-disk
// key: never renamed, never reused.
var glassAspLoseLife = game.DelayedBody("old-d096/glass-asp-lose-life",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		if p.Player == uuid.Nil {
			return nil
		}
		if pl := g.PlayerByIDForEffect(p.Player); pl == nil || pl.Eliminated {
			return nil
		}
		return g.ChangePlayerLifeForEffect(item.SourceCardID, p.Player, -2)
	})
