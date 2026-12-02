package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vampiric Sliver — Creature — Sliver {3}{B}, 3/3 (Time Spiral, #5596):
//
//	"All Sliver creatures have 'Whenever a creature dealt damage by this
//	 creature this turn dies, put a +1/+1 counter on this creature.'"
//
// Blood Cultist's trigger (a creature other than the source that the source
// dealt damage to this turn dying), granted to every Sliver creature on the
// battlefield, whoever controls it.
//
// No simplification.
func init() {
	const grant = "vampiric-sliver/damaged-creature-dies-counter"
	effects.Register(effects.Spec{
		OracleID:     "448037c0-20b5-4ca4-9d8f-2702b4697127",
		Name:         "Vampiric Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Triggered: []game.TriggeredAbility{effects.S82OldD101DamagedCreatureDiesCounter("Vampiric Sliver")},
			Text:      "Whenever a creature dealt damage by this creature this turn dies, put a +1/+1 counter on this creature.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, grant),
		},
	})
}
