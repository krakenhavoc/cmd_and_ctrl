package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Worldspine Wurm — Creature — Wurm {8}{G}{G}{G}, 15/15:
//
//	"Trample
//	 When this creature dies, create three 5/5 green Wurm creature
//	 tokens with trample.
//	 When Worldspine Wurm is put into a graveyard from anywhere, shuffle
//	 it into its owner's library."
//
// When it dies both abilities trigger, and the tokens come whichever
// resolves first, since the dies
// trigger looks back in time (CR 603.10a) and does not need the card.
// Put into a graveyard from anywhere else, only the shuffle fires. The shuffle is
// the graveyard trigger (#2038,
// WhenThisIsPutIntoAGraveyardFromAnywhereShuffleItIn).
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "254f87cc-e0c2-484d-b5e8-1ea8c366990c",
		Name:            "Worldspine Wurm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			// #8820: the three 5/5s it leaves are declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Worldspine Wurm — create three 5/5 green Wurm tokens with trample",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("5/5 green Wurm with trample"), N: 3})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 3, CreatureTokens: 3, CreatureTokenPower: 5, CreatureTokenToughness: 5, CreatureTokenKeywords: "trample"}),
			effects.WhenThisIsPutIntoAGraveyardFromAnywhereShuffleItIn("Worldspine Wurm — shuffle it into its owner's library"),
		},
	})
}
