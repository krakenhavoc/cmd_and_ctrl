package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hunter Sliver — Creature — Sliver {1}{R}, 1/1 (Legions, S82 OLD gap batch
// d034, #5609):
//
//	"All Sliver creatures have provoke. (Whenever a Sliver attacks, its
//	 controller may have target creature defending player controls untap and
//	 block it if able.)"
//
// A granted triggered ability (ADR 0093) on every Sliver at the table, this one
// included: each Sliver's controller makes the choice (CR 702.39a), and each
// attacking Sliver triggers separately.
//
// No simplification.
func init() {
	const grant = "hunter-sliver/provoke"
	effects.Register(effects.Spec{
		OracleID:     "f28b2ebe-49ef-4585-9bf2-7340abf3f0d3",
		Name:         "Hunter Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Triggered: []game.TriggeredAbility{effects.Provoke()},
			Text:      "Provoke (Whenever this creature attacks, you may have target creature defending player controls untap and block it if able.)",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, grant),
		},
	})
}
