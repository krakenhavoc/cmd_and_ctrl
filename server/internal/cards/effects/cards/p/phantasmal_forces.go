package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phantasmal Forces — Creature — Illusion {3}{U}, 4/1 (Limited Edition Alpha,
// S82 OLD batch 901, #5642):
//
//	"Flying
//	 At the beginning of your upkeep, sacrifice this creature unless you pay
//	 {U}."
//
// Spindrift Drake's upkeep pay-or-sacrifice with a fixed {U}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "06a158c6-7e36-49f8-a8e0-a7b7df5fd7ed",
		Name:            "Phantasmal Forces",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Phantasmal Forces — sacrifice this creature unless you pay {U}",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     "{U}",
						Question: "Phantasmal Forces — pay {U} or sacrifice Phantasmal Forces?",
						Else:     effects.UpkeepSacrificeSource,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
