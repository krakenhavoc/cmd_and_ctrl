package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Astral Arena — Plane — Kolbahan (Planechase Anthology, S82 gap7, #6479):
//
//	"No more than one creature can attack each combat.
//	 No more than one creature can block each combat.
//	 Whenever chaos ensues, Astral Arena deals 2 damage to each creature."
//
// A plane (ADR 0216 §6). The two statics are Silent Arbiter's attack limit and
// block limit, read from the command zone while the plane is face up
// (CR 901.7). The chaos ability (CR 311.7) deals 2 damage from the plane to each
// creature on the battlefield, all at once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "805f9dc2-e172-481d-bae7-9a136a3d1e49",
		Name:         "Astral Arena",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2}},
		AttackLimits: []game.AttackLimit{effects.NoMoreThanNCanAttackEachCombat(1)},
		BlockRules:   []game.BlockRule{effects.NoMoreThanNCanBlockEachCombat(1)},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WheneverChaosEnsues("Astral Arena — 2 damage to each creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DamageEachMatching(effects.NewContext(g, item), effects.Creature(), 2)
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2}),
		},
	})
}
