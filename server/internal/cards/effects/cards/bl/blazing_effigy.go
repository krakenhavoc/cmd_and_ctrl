package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blazing Effigy — Creature — Elemental {1}{R}, 0/3 (Legends, S82 OLD batch 868,
// #5639):
//
//	"When this creature dies, it deals X damage to target creature, where X is 3
//	 plus the amount of damage dealt to this creature this turn by other sources
//	 named Blazing Effigy."
//
// Bogardan Firefiend's dies trigger with a creature target. X is read as the
// trigger resolves (CR 608.2h): the turn's record of damage dealt to permanents
// (each entry names its source as it dealt the damage, damage after replacement
// and prevention), summed for this object, whether combat damage or not, over
// sources other than itself named Blazing Effigy. The damage is dealt by the
// Effigy as it last existed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7879b37c-5e2a-4945-9378-47744b715a6c",
		Name:         "Blazing Effigy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisDies("Blazing Effigy — it deals X damage to target creature",
				effects.SourceDealsComputedDamageToEachLegalTarget(func(ctx *effects.Context) int {
					return 3 + ctx.Game.DamageDealtToPermanentThisTurnByOtherSourcesNamedForEffect(ctx.Source(), "Blazing Effigy")
				})), effects.TargetCreature("target creature")), effects.ForTargets(effects.DamageToTarget(0, 3))),
		},
	})
}
