package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myojin of Life's Web — Legendary Creature — Spirit {6}{G}{G}{G}, 8/8
// (Champions of Kamigawa, S82 OLD gap batch d114, #5603):
//
//	"Myojin of Life's Web enters with a divinity counter on it if you cast it
//	 from your hand.
//	 Myojin of Life's Web has indestructible as long as it has a divinity
//	 counter on it.
//	 Remove a divinity counter from Myojin of Life's Web: Put any number of
//	 creature cards from your hand onto the battlefield."
//
// MyojinOfDivinity's counter and cost with Ghalta's put: one prompt over the
// creature cards in your hand with a floor of zero, the picks entering together
// (they are put, not cast).
//
// No simplification.
func init() {
	const name = "Myojin of Life's Web"
	effects.Register(effects.MyojinOfDivinity("8e3eafd7-5823-4cc1-bdb8-c456580e395a", name, "Put any number of creature cards from your hand onto the battlefield.",
		game.Purpose{Answers: game.AnswerValue},
		func(g *game.Game, item *game.StackItem) error {
			return effects.PutFromHandOntoBattlefield{
				Player:   item.Controller,
				Match:    effects.Creature(),
				Optional: true,
				Max:      len(effects.HandCardsMatching(g, item.Controller, effects.Creature())),
				Label:    name + " — put any number of creature cards from your hand onto the battlefield",
			}.Apply(effects.NewContext(g, item))
		}))
}
