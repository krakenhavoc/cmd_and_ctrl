package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gangrenous Goliath — Creature — Zombie Giant {3}{B}{B}, 4/4 (Onslaught):
//
//	"Tap three untapped Clerics you control: Return this card from your
//	 graveyard to your hand."
//
// Multani's activation from the graveyard (CR 602.5) with Root-Kin Ally's
// tap-other-creatures cost over three untapped Clerics.
//
// No simplification.
func init() {
	const tapThree = "three untapped Clerics you control"
	effects.Register(effects.Spec{
		OracleID:     "103c6037-18ff-44d8-84a1-fd6bdb3040c5",
		Name:         "Gangrenous Goliath",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap three untapped Clerics you control: Return this card from your graveyard to your hand.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
				Count:  3,
				Filter: effects.TargetPermanent(tapThree, effects.Creature(), effects.OfCreatureType("Cleric")),
				Label:  tapThree,
			}},
			Zones:  []game.ZoneKind{game.ZoneGraveyard},
			Effect: effects.ReturnThisCardFromYourGraveyardToYourHand,
		}},
	})
}
