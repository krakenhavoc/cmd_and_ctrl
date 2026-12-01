package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brothers of Fire — Creature — Human Shaman {1}{R}{R}, 2/2 (The Dark, S82 OLD b857, #5638):
//
//	"{1}{R}{R}: This creature deals 1 damage to any target and 1 damage to you."
//
// Both halves are one damage event (CR 120.2); a target that has become illegal is not dealt
// damage while you still are. Mana-only, so it works the turn it arrives and repeats.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee9208e7-2075-45b9-9ed7-b18e1a280d79",
		Name:         "Brothers of Fire",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}{R}: This creature deals 1 damage to any target and 1 damage to you.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Cost:    effects.ManaCost("{1}{R}{R}"),
			Targets: effects.TargetAny(),
			Effect:  effects.OldB857TargetAndYou(effects.OldB857Fixed(1), effects.OldB857Fixed(1)),
		}},
	})
}
