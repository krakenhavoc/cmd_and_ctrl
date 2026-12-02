package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Specter's Shroud — Artifact — Equipment {2} (Darksteel, S82 OLD gap batch d067,
// #5605):
//
//	"Equipped creature gets +1/+0.
//	 Whenever equipped creature deals combat damage to a player, that player
//	 discards a card.
//	 Equip {1}"
//
// Whispersteel Dagger's trigger (the damaged player is the event's target) with
// Despair's discard: the player discards a card of their own choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dbc2b0f9-73e8-41b7-9d64-07f86fbc5d6c",
		Name:         "Specter's Shroud",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 0)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.Cmdr2S45EquippedCreatureDealtCombatDamageToAPlayer,
				"Specter's Shroud — that player discards a card",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger != nil {
						return effects.DiscardOne(g, item, item.Trigger.Event.Target)
					}
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{1}")},
	})
}
