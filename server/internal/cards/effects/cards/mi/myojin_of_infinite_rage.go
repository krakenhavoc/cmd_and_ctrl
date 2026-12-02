package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myojin of Infinite Rage — Legendary Creature — Spirit {7}{R}{R}{R}, 7/4
// (Champions of Kamigawa, S82 OLD gap batch d114, #5603):
//
//	"Myojin of Infinite Rage enters with a divinity counter on it if you cast it
//	 from your hand.
//	 Myojin of Infinite Rage has indestructible as long as it has a divinity
//	 counter on it.
//	 Remove a divinity counter from Myojin of Infinite Rage: Destroy all lands."
//
// MyojinOfDivinity's counter and cost with Armageddon's sweep: every land of
// every player, the controller's included, destroyed together.
//
// No simplification.
func init() {
	const name = "Myojin of Infinite Rage"
	effects.Register(effects.MyojinOfDivinity("aba1d01e-c340-47a3-8432-9d8c4a5cdfe0", name, "Destroy all lands.",
		game.Purpose{Answers: game.AnswerRemove},
		func(g *game.Game, item *game.StackItem) error {
			return effects.DestroyAllMatching{Match: effects.Land()}.Apply(effects.NewContext(g, item))
		}))
}
