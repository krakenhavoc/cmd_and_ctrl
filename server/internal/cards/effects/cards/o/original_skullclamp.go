package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Original Skullclamp — Artifact — Equipment {1} (Unknown Event, S82 gap7
// f065, #6479):
//
//	"Equipped creature gets +1/+1.
//	 Whenever equipped creature dies, draw two cards.
//	 Equip {1}"
//
// Skullclamp's body with the printed +1/+1 (the "original" text).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6da2b7c2-e04d-43c4-9cbb-0bc17feb060d",
		Name:         "Original Skullclamp",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 1)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.EquippedCreatureDied(ev, source)
			}, "Original Skullclamp — draw two cards", effects.Do(effects.DrawCards{N: 2})),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{1}"),
		},
	})
}
