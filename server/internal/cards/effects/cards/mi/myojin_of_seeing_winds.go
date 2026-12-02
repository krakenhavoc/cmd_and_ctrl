package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myojin of Seeing Winds — Legendary Creature — Spirit {7}{U}{U}{U}, 3/3
// (Champions of Kamigawa, S82 OLD gap batch d114, #5603):
//
//	"Myojin of Seeing Winds enters with a divinity counter on it if you cast it
//	 from your hand.
//	 Myojin of Seeing Winds has indestructible as long as it has a divinity
//	 counter on it.
//	 Remove a divinity counter from Myojin of Seeing Winds: Draw a card for each
//	 permanent you control."
//
// MyojinOfDivinity's counter and cost. The permanents are counted as the ability
// resolves (CR 608.2h), the Myojin among them while it is still on the
// battlefield.
//
// No simplification.
func init() {
	const name = "Myojin of Seeing Winds"
	effects.Register(effects.MyojinOfDivinity("87f746a3-ca6b-404e-99cc-290a0b23f9c4", name, "Draw a card for each permanent you control.",
		game.Purpose{Answers: game.AnswerValue},
		func(g *game.Game, item *game.StackItem) error {
			n := effects.CountControlled(g, item.Controller, func(game.Card) bool { return true })
			return effects.DrawCards{Player: item.Controller, N: n}.Apply(effects.NewContext(g, item))
		}))
}
