package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Hope — Creature — Wall {W}, 0/3 (Legions, #5609):
//
//	"Defender
//	 Whenever this creature is dealt damage, you gain that much life."
//
// Defender is a printed keyword; the trigger is Kami of the Honored Dead's,
// batched at the end of the damage step so simultaneous damage gains once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e43055c7-2245-4544-b0b4-ee30dc1ebf14",
		Name:            "Wall of Hope",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{{
			Watches:       []game.EventKind{game.EventDealDamage},
			DamageWatch:   game.DamageWatch{DealtToSelfOnly: true}, // #9896
			DamagedPayoff: true,
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B35SelfWasDealtDamage(ev, source)
			},
			Key:        "Wall of Hope — you gain that much life",
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect:     effects.CmdrB1GainThatMuchDamage,
		}},
	})
}
