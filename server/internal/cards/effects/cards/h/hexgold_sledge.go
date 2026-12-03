package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hexgold Sledge — Artifact — Equipment {2}{R} (Alchemy):
//
//	"For Mirrodin! (When this Equipment enters, create a 2/2 red Rebel
//	 creature token, then attach this to it.)
//	 When Hexgold Sledge enters, conjure a card named Goblin Gaveleer onto
//	 the battlefield.
//	 Equipped creature gets +1/+0.
//	 Equip {1}"
//
// For Mirrodin! is Mirran Bardiche's trigger; the second enter trigger
// conjures a real Goblin Gaveleer (ADR 0099 amendment 2026-11-24). The two
// triggers are separate abilities, ordered by the controller (CR 603.3b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad1695cc-d2b6-46c5-a092-774658454566",
		Name:         "Hexgold Sledge",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ForMirrodin("Hexgold Sledge"),
			effects.WhenThisEnters("Hexgold Sledge — conjure a card named Goblin Gaveleer onto the battlefield",
				effects.Do(effects.CheckConjure("Hexgold Sledge",
					effects.Conjure{Names: []string{"Goblin Gaveleer"}, Zone: game.ZoneBattlefield}))),
		},
		Static:    []game.StaticAbility{effects.PumpAttached(1, 0)},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{1}")},
	})
}
