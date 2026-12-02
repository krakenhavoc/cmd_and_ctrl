package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cloak and Dagger — Kindred Artifact — Rogue Equipment {2} (Morningtide,
// #5592):
//
//	"Equipped creature gets +2/+0 and has shroud. (It can't be the target of
//	 spells or abilities.)
//	 Whenever a Rogue creature enters, you may attach this Equipment to it.
//	 Equip {3}"
//
// Cori-Steel Cutter's equipment shape: a +2/+0 and a shroud grant to the
// equipped creature, equip {3}, and a "you may attach" offered when any Rogue
// creature enters under any player's control (the Equipment is not itself a
// creature, so its own entry does not ask). The attach is made as the trigger
// resolves, to that creature if both are still on the battlefield (CR 701.3b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "73ca14bb-0586-4716-8d4c-738a93950ed5",
		Name:         "Cloak and Dagger",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(2, 0),
			effects.GrantToAttached("shroud"),
		},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, effects.OldD056CreatureOfTypeEntered("Rogue"),
				"Cloak and Dagger — attach it to the Rogue",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil || !effects.OnBattlefield(g, item.SourceCardID) || !effects.OnBattlefield(g, item.Trigger.Event.CardID) {
						return nil
					}
					return g.AttachSourceForEffect(item, game.TargetRef{Kind: game.TargetCard, ID: item.Trigger.Event.CardID})
				}),
				"Cloak and Dagger — attach it to the entering Rogue?"),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{3}"),
		},
	})
}
