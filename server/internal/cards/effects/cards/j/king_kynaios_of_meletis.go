package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// King Kynaios of Meletis — Legendary Creature — Human Soldier {2}{R}{W},
// 3/3 (Mystery Booster playtest, S82 GAP7 batch f238, seam S7-22, #6479):
//
//	"Slayers of Agnomakhos — You may have Kynaios as your commander
//	 alongside Tiro.
//	 First strike
//	 At the beginning of your end step, you and target opponent each draw a
//	 card."
//
// Slayers of Agnomakhos is a deck-construction rule (CR 903.3a): the deck
// checker pairs Kynaios with King Tiro of Meletis as two commanders
// (deck/commander_variants.go). The end-step trigger is Flumph's draw: you
// draw, then the still-legal target opponent does, the second waiting for
// any prompt the first asks (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a56b8c20-c9cc-498a-884f-9f7c1a4cee44",
		Name:            "King Kynaios of Meletis",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.AtYourEndStep("King Kynaios of Meletis — you and target opponent each draw a card",
				effects.YouAndTargetOpponentEachDraw()),
				effects.TargetPlayer("target opponent", effects.Opponent())), effects.ForTargets(game.TargetPurpose{Slot: 0, Draws: 1})),
		},
	})
}
