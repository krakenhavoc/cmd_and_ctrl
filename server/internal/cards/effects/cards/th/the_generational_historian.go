package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Generational Historian (Unknown Event playtest card; S82 GAP9 h015,
// seam S9-07):
//
//	Before the game begins, if The Generational Historian is your
//	commander, choose a year. Your deck can contain only cards released in
//	that year. (Legal text, for once, is a great place to check. Specific
//	versions matter.)
//	Spells released in the chosen year cost {1} less to cast. If the chosen
//	year is in the 1990s, they also cost {W}{U}{B}{R}{G} less to cast,
//	reducing only the amount of colored mana you pay.
//
// The year is the commander row's deck choice ("{choice: 1997}",
// deck/deck_choices.go); the deck checker holds every card's printing to it
// (deck/deck_by_printing.go) and refuses the choice on a Historian that is
// not the commander, so only a commander carries a year into the game.
// "Spells" is everyone's. A spell was released in the year when the
// printing its card shows was (game.Card.Printed.ReleasedAt); a copy or a
// token shows none. The 1990s reduction is Morophon's colours-only
// five-colour unit (CR 118.7, UnitColorsOnly).
func init() {
	unit, err := game.ParseCost("{W}{U}{B}{R}{G}")
	if err != nil {
		panic("effects.The Generational Historian: " + err.Error())
	}
	nineties := effects.CostsLess(1, "If the chosen year is in the 1990s, they also cost {W}{U}{B}{R}{G} less to cast, reducing only the amount of colored mana you pay.",
		effects.SpellReleasedInSourcesChosenYear(), effects.SourcesChosenYearInThe1990s())
	nineties.Unit = &unit
	nineties.UnitColorsOnly = true
	effects.Register(effects.Spec{
		OracleID:     "409fc553-a5e2-44fa-87eb-cd88eded5a75",
		Name:         "The Generational Historian",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Spells released in the chosen year cost {1} less to cast.", effects.SpellReleasedInSourcesChosenYear()),
			nineties,
		},
	})
}
