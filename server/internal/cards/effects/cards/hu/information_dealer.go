package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Information Dealer — Creature — Human Wizard {1}{U}, 1/1 (Onslaught, S82 gap
// batch d046, #5610):
//
//	"{T}: Look at the top X cards of your library, where X is the number of
//	 Wizards on the battlefield, then put them back in any order."
//
// Mirri's Guile's look-at-top primitive with X counted as the ability resolves
// (every Wizard on the battlefield, whoever controls it, Information Dealer
// itself included, read through the layered view). Looking is not revealing, so
// only you see the cards; with no Wizards nothing is looked at.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52d10e81-c8ae-44bb-bb83-f4fe737f30d7",
		Name:         "Information Dealer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Look at the top X cards of your library, where X is the number of Wizards on the battlefield, then put them back in any order.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.RecomputeLayersIfStaleLocked()
				wizard := ctx.TextSubtype("Wizard")
				n := effects.CmdrB5CountBattlefield(g, item.Controller, func(c game.Card) bool { return c.HasSubtype(wizard) })
				if n <= 0 {
					return nil
				}
				return effects.LookAtTop{N: n}.Apply(ctx)
			},
		}},
	})
}
