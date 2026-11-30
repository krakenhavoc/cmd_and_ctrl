package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// D'Avenant Archer — Creature — Human Soldier Archer {2}{W}, 1/2 (Legends, S82
// OLD batch 868, #5639):
//
//	"{T}: This creature deals 1 damage to target attacking or blocking
//	 creature."
//
// Prodigal Sorcerer's {T} ping with an attacking-or-blocking target (Righteous
// Blow's): the target must be attacking or blocking as the ability is put on
// the stack and again as it resolves (CR 608.2b), and it can't be activated
// while the Archer is summoning sick (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "81bc4a5e-812f-4809-b6df-271c3c22f4fc",
		Name:         "D'Avenant Archer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to target attacking or blocking creature.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
		}},
	})
}
