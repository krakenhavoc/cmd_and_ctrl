package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Coral Trickster — Creature — Merfolk Rogue {1}{U}, 2/1 (Duel Decks: Ajani vs.
// Nicol Bolas, S82 gap batch c014, #5555):
//
//	"Morph {U}
//	 When this creature is turned face up, you may tap or untap target
//	 permanent."
//
// Bounding Krasis's tap-or-untap choice on a turned-face-up trigger: the
// permanent is targeted as the trigger goes on the stack and the controller
// picks tap, untap or neither as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "11a163cc-ade3-4b55-b50e-3b3bf7e1962c",
		Name:             "Coral Trickster",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Coral Trickster — you may tap or untap target permanent", effects.NemMayTapOrUntapTheTarget("Coral Trickster")),
				effects.TargetPermanent("target permanent")),
		},
	})
}
