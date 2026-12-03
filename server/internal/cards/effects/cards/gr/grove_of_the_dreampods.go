package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grove of the Dreampods — Plane — Fabacin (March of the Machine Commander,
// S82 gap7 f001, #6479):
//
//	"When you planeswalk to Grove of the Dreampods and at the beginning of
//	 your upkeep, reveal cards from the top of your library until you reveal
//	 a creature card. Put that card onto the battlefield and the rest on the
//	 bottom of your library in a random order.
//	 Whenever chaos ensues, return target creature card from your graveyard
//	 to the battlefield."
//
// A plane (ADR 0216 §6): the first is ONE ability with two trigger
// conditions, controlled by the planar controller (CR 901.6), and it reveals
// from that player's library (RevealUntilThenPutOntoBattlefield: a library
// with no creature card is revealed whole and goes to the bottom in a random
// order). The chaos ability (CR 311.7) is The Pyramid of Mars's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3e553881-bac7-4830-b739-3b8c6aa0ded6",
		Name:         "Grove of the Dreampods",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Grove of the Dreampods — reveal until a creature card; put it onto the battlefield and the rest on the bottom in a random order",
				effects.Do(effects.RevealUntilThenPutOntoBattlefield{
					Match:  game.Card.IsCreature,
					Reason: "Grove of the Dreampods — reveal until a creature card",
				})),
			effects.Targeting(effects.WheneverChaosEnsues("Grove of the Dreampods — return target creature card from your graveyard to the battlefield",
				effects.S82Bro10ReturnTargetToBattlefield(false)),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature())),
		},
	})
}
