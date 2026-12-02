package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Skycutter — Creature — Goblin Warrior {1}{R}, 2/1 (Time Spiral, S82
// OLD gap batch d096, #5596):
//
//	"Sacrifice this creature: It deals 2 damage to target creature with flying.
//	 That creature loses flying until end of turn."
//
// Aerie Ouphes' sacrifice cost with the Skycutter's damage as it last existed
// (CR 608.2h), then Burning Palm Efreet's loss of flying until end of turn on the
// same target, judged again as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "34ee9883-ed7f-4c63-987f-96a5474c195d",
		Name:         "Goblin Skycutter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: It deals 2 damage to target creature with flying. That creature loses flying until end of turn.",
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, Damage: 2, UntilEndOfTurn: game.TargetHarm}),
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature with flying", effects.HasKeyword("flying")),
			Effect:  effects.OldD096SkycutterStrike,
		}},
	})
}
