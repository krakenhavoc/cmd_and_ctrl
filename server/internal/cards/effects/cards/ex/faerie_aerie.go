package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Faerie Aerie — Artifact — Contraption (Unstable, S82 GAP7 f146, #6479):
//
//	"Whenever you crank this Contraption, create two 1/1 blue Faerie Spy
//	 creature tokens with flying, haste, and "Whenever this token deals
//	 combat damage to a player, draw a card." Exile them at the beginning
//	 of the next end step."
//
// The Faerie Spy is the printed token with its trigger (a catalog template,
// effects.PrintedGap7F146FaerieSpy); the exile is one delayed trigger
// (CR 603.7) over both tokens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "22b92238-4d6a-483d-b916-fbb07c831870",
		Name:         "Faerie Aerie",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Faerie Aerie", effects.FaerieAerieTokens),
		},
	})
}
