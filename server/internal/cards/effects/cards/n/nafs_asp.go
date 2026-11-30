package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nafs Asp — Creature — Snake {G}, 1/1 (Arabian Nights, S82 OLD batch 891,
// #5641):
//
//	"Whenever this creature deals damage to a player, that player loses 1 life
//	 at the beginning of their next draw step unless they pay {1} before that
//	 draw step."
//
// Sabertooth Cobra's shape (#6220): a delayed trigger at that player's next
// draw step carrying the payment; they may pay {1} any time they have priority
// until that step begins, and paying removes it.
//
// No simplification.
func init() {
	const label = "Nafs Asp — that player loses 1 life at their next draw step unless they pay {1}"
	effects.Register(effects.Spec{
		OracleID:     "da7bc9d6-a0cc-407a-bed9-d677c2dd74f2",
		Name:         "Nafs Asp",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtDamageToAPlayer, label, func(g *game.Game, item *game.StackItem) error {
				victim := item.Trigger.Event.Target
				if p := g.PlayerByIDForEffect(victim); p == nil || p.Eliminated {
					return nil
				}
				return effects.ScheduleDelayedTrigger{
					Label:       "Nafs Asp — lose 1 life unless they pay {1}",
					At:          game.StepDraw,
					TurnOf:      victim,
					Body:        nafsAspLoseLife,
					Params:      game.EffectParams{Player: victim},
					PayToCancel: &game.PayToCancel{Player: victim, Cost: "{1}"},
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// nafsAspLoseLife is the delayed trigger: the player loses 1 life. An on-disk
// key: never renamed, never reused.
var nafsAspLoseLife = game.DelayedBody("old-b891/nafs-asp-lose-life",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		if p.Player == uuid.Nil {
			return nil
		}
		if pl := g.PlayerByIDForEffect(p.Player); pl == nil || pl.Eliminated {
			return nil
		}
		return g.LoseLifeEachKeyedForEffect(item.SourceCardID, []uuid.UUID{p.Player}, 1, game.KeyedTail{})
	})
