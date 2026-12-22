package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ironclaw Buzzardiers — Creature — Orc Scout {2}{R}, 2/2 (Time Spiral, S82 OLD
// gap batch d096, #5596):
//
//	"This creature can't block creatures with power 2 or greater.
//	 {R}: This creature gains flying until end of turn."
//
// Brassclaw Orcs' block rule, judged against the attacker's power as blockers
// are declared, and a self grant of flying until the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9d546a53-5beb-40f5-b358-377810c8a75d",
		Name:         "Ironclaw Buzzardiers",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBlockAttackers(effects.OnSelf(), effects.OnMatching(effects.And(effects.Creature(), effects.PowerGE(2))),
				"it can't block creatures with power 2 or greater"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gains flying until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{"flying"}}},
			Cost:    effects.ManaCost("{R}"),
			Effect:  effects.ThisCreatureUntilEOT("Ironclaw Buzzardiers — flying until end of turn", 0, 0, "flying"),
		}},
	})
}
