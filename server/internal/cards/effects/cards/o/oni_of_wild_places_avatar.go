package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oni of Wild Places Avatar — Vanguard (MTGO Vanguard, hand +0, life -2):
//
//	"Creatures you control have haste.
//	 At the beginning of your upkeep, return a creature you control to its
//	 owner's hand."
//
// A static and a trigger of a vanguard, working from its owner's command
// zone (CR 902.7, ADR 0232). The haste is granted to every creature its
// owner controls; the upkeep return is Oni of Wild Places' own, for any
// creature: not targeted and not optional, the creature picked as it
// resolves (CR 608.2d), and nothing happens when its owner controls none.
// No simplification.
func init() {
	grant := effects.KeywordGrant(effects.CreaturesYouControl, "haste")
	grant.Label = "Creatures you control have haste."
	effects.Register(effects.Spec{
		OracleID:     "e5d807cd-25a0-4ee9-8016-d0e1e2cfb011",
		Name:         "Oni of Wild Places Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{grant},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Oni of Wild Places Avatar — return a creature you control", effects.Do(effects.ReturnOneYouControl{
				Match:    effects.MatchCreature,
				Question: "Oni of Wild Places Avatar — return a creature you control to its owner's hand",
			})),
		},
	})
}
