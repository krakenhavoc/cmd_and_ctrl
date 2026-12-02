package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Filthy Cur — Creature — Dog {1}{B}, 2/2 (Odyssey, S82 gap batch d014, #5613):
//
//	"Whenever this creature is dealt damage, you lose that much life."
//
// Barbed Servitor's damage trigger with a life loss to the Cur's controller
// instead of an opponent. It waits for the damage dealt together to finish, so
// "that much" is the total (CR 120.3, CR 510.2). It is life loss, not damage,
// so prevention does not stop it; the controller is read as the trigger
// resolves.
//
// No simplification.
func init() {
	const label = "Filthy Cur — you lose that much life"
	effects.Register(effects.Spec{
		OracleID:     "4aa9764a-39ab-4d55-bc71-45f83035fb4c",
		Name:         "Filthy Cur",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B35SelfWasDealtDamage(ev, source)
			},
			Key:        label,
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
					return nil
				}
				return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -item.Trigger.Event.Amount)
			},
		}},
	})
}
