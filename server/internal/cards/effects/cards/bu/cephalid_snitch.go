package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cephalid Snitch — Creature — Octopus Wizard {1}{U}, 1/1 (Torment, S82 gap
// d001, #5612):
//
//	"Sacrifice this creature: Target creature loses protection from black until
//	 end of turn."
//
// A layer 6 ability-removing effect on the target with its own timestamp (CR
// 613.1f), so it removes the protection from black the creature has now and a
// grant given before it, and a grant given later puts it back.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15093579-8258-41d2-9738-aaa7e3824c40",
		Name:         "Cephalid Snitch",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Target creature loses protection from black until end of turn.",
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature"),
			Effect: effects.S82OldD001TargetLosesKeywordUntilEOT(game.ProtectionFromColor("B"),
				"Cephalid Snitch — loses protection from black until end of turn"),
		}},
	})
}
