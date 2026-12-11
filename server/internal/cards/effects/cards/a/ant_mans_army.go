package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ant-Man's Army — Creature — Insect {2}{G}, 3/2 (Marvel Super Heroes,
// #4455):
//
//	"When this creature enters, create a Food token or a Treasure token."
//
// The choice between the two tokens is made as the trigger resolves
// (CR 608.2c), the shape Tireless Provisioner's landfall already uses:
// CreateFoodOrTreasure, Treasure first, then Food. The step declares the
// footprint of either answer (effects.CreateFoodOrTreasureStep, ADR 0018's
// amendment of 2026-12-11): Food and Treasure are both inert templates with
// no trigger, static or replacement of their own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "34c0f75d-10a9-428d-b202-3defb3949090",
		Name:         "Ant-Man's Army",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Ant-Man's Army — create a Food token or a Treasure token",
				effects.Do(effects.CreateFoodOrTreasureStep{Question: "Ant-Man's Army — create a Food token or a Treasure token"})),
		},
	})
}
