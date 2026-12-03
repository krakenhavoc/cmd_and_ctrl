package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Unknown Wizard — Legendary Creature — Human Wizard {2}{W}{U}{B}{R}{G}, 6/6
// (Unknown Event, S82 gap7 f166, #6479):
//
//	"Eminence — As long as The Unknown Wizard is in the command zone or on the
//	 battlefield, other playtest cards you cast cost {1} less to cast.
//	 Whenever The Unknown Wizard enters or attacks, look at the top ten cards of
//	 your library. You may put a legendary playtest card from among them onto the
//	 battlefield. Put the rest on the bottom in a random order."
//
// The eminence line is The Ur-Dragon's cost form (ADR 0140): it applies in the
// command zone and on the battlefield only, and never to The Unknown Wizard's own
// spell. A playtest card is a fact of the card's printing (game.PrintedFacts,
// S7-10), and a legendary permanent card among the ten may go onto the
// battlefield. The cards are looked at, not revealed; the rest go to the bottom
// in a random order whether or not one was put.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29ef75e2-e3c9-4491-8345-b40ff39caadd",
		Name:         "The Unknown Wizard",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.Eminence(effects.CostsLess(1, "Eminence — other playtest cards you cast cost {1} less to cast.", effects.YourSpell(), effects.OtherPlaytestSpell())),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Unknown Wizard — look at the top ten cards, you may put a legendary playtest card onto the battlefield, the rest on the bottom in a random order",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PutFromLibraryOntoBattlefield{
						Player:   item.Controller,
						Cards:    g.LookAtTopOfLibraryForEffect(item.Controller, 10),
						Match:    effects.And(effects.Legendary(), effects.PlaytestPrinting()),
						Max:      1,
						Optional: true,
						Label:    "The Unknown Wizard — you may put a legendary playtest card onto the battlefield",
						ThenTail: effects.PutRestOnBottomInRandomOrderTail,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
