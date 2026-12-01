package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sentinel — Artifact Creature — Shapeshifter {4}, 1/1 (Legends, S82 OLD
// b866, #5639):
//
//	"{0}: This creature's base toughness becomes equal to 1 plus the power of
//	 target creature blocking or blocked by this creature. (This effect lasts
//	 indefinitely.)"
//
// The target is a creature in combat with the Sentinel (Steadfast Armasaur's
// source-relative target). As the ability resolves the target's power is read
// as it is, or as it last existed (CR 608.2h), and the Sentinel's base
// toughness is set to one more than that: a layer 7b effect (CR 613.4b)
// pinned to the Sentinel for good (CR 611.2a), so counters and pumps still
// apply on top. A {0} cost, so it can be activated any number of times.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c30e8efb-d097-4388-8d5c-1037ccc29fba",
		Name:         "Sentinel",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{0}: This creature's base toughness becomes equal to 1 plus the power of target creature blocking or blocked by this creature.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.ManaCost("{0}"),
			Targets: effects.BlockingOrBlockedBySource(effects.TargetCreature("target creature blocking or blocked by this creature")),
			Effect:  effects.OldB866SentinelToughness,
		}},
	})
}
