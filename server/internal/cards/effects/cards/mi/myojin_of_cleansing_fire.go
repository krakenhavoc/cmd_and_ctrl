package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myojin of Cleansing Fire — Legendary Creature — Spirit {5}{W}{W}{W}, 4/6
// (Champions of Kamigawa, S82 OLD gap batch d114, #5603):
//
//	"Myojin of Cleansing Fire enters with a divinity counter on it if you cast
//	 it from your hand.
//	 Myojin of Cleansing Fire has indestructible as long as it has a divinity
//	 counter on it.
//	 Remove a divinity counter from Myojin of Cleansing Fire: Destroy all other
//	 creatures."
//
// The counter, the indestructible and the cost are MyojinOfDivinity's (Myojin of
// Night's Reach's). The sweep is Worldslayer's "all other", every creature of
// every player but the Myojin itself, destroyed together as the ability resolves
// (a regeneration shield is used, an indestructible creature survives).
//
// No simplification.
func init() {
	const name = "Myojin of Cleansing Fire"
	effects.Register(effects.MyojinOfDivinity("c7b088d6-031b-4e50-aa07-69f4fd26df79", name, "Destroy all other creatures.",
		game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}, Answers: game.AnswerRemove},
		func(g *game.Game, item *game.StackItem) error {
			return effects.DestroyAllMatching{Match: effects.And(effects.Creature(), effects.OtherThan(item.SourceCardID))}.Apply(effects.NewContext(g, item))
		}))
}
