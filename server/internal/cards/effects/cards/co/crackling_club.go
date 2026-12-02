package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crackling Club — Enchantment — Aura {R} (Torment, S82 gap d002, #5612):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+0.
//	 Sacrifice this Aura: It deals 1 damage to target creature."
//
// Military Discipline's +1/+0 and Fire Whip's sacrifice ability: the Aura is the
// damage source, as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "876affb5-155d-4268-9e46-4437a9fbccc7",
		Name:         "Crackling Club",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 0)},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: It deals 1 damage to target creature.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
		}},
	})
}
