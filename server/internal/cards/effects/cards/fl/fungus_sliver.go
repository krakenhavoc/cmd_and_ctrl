package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fungus Sliver — Creature — Fungus Sliver {3}{G}, 2/2 (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"All Sliver creatures have "Whenever this creature is dealt damage, put a
//	 +1/+1 counter on it.""
//
// Spiteful Sliver's tribal grant of a triggered ability (ADR 0093) over every
// Sliver at the table, with Fungusaur's enrage body: one trigger for each batch
// of damage dealt together, and the counter goes on only if the Sliver survived.
//
// No simplification.
const fungusSliverGrant = "fungus-sliver/enrage-counter"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "885c47cb-64fb-4c83-a9ca-4f2eecb7d3e5",
		Name:         "Fungus Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: fungusSliverGrant,
			Triggered: []game.TriggeredAbility{
				effects.Cmdr2B08EnrageTrigger("Fungus Sliver — put a +1/+1 counter on it", effects.PlusOneCountersOnThis(1)),
			},
			Text: "Whenever this creature is dealt damage, put a +1/+1 counter on it.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, fungusSliverGrant),
		},
	})
}
