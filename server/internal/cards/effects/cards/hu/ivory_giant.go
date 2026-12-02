package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ivory Giant — Creature — Giant {5}{W}{W}, 3/4 (Time Spiral, S82 OLD gap batch
// d096, #5596):
//
//	"When this creature enters, tap all nonwhite creatures.
//	 Suspend 5—{W}"
//
// Suspend 5—{W} is the keyword's special action (CR 702.62a), the upkeep
// countdown, the free cast and the haste. The enters trigger taps every nonwhite
// creature on the battlefield as one group, whoever controls it, read as the
// trigger resolves through the layered colours (colourless is nonwhite).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "38132f50-9e2d-433b-9f2f-9bd0a7925b68",
		Name:           "Ivory Giant",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(5, "{W}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Ivory Giant — tap all nonwhite creatures", effects.OldD096TapAllNonwhiteCreatures),
		},
	})
}
