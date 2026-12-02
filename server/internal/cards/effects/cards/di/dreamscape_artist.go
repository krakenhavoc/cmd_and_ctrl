package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dreamscape Artist — Creature — Human Spellshaper {1}{U}, 1/1 (Time Spiral,
// #5595, S82 gap batch d082):
//
//	"{2}{U}, {T}, Discard a card, Sacrifice a land: Search your library for up to
//	 two basic land cards, put them onto the battlefield, then shuffle."
//
// A Spellshaper's discard cost (Balloon Peddler) with Arcane Spyglass's land
// sacrifice, then Burnished Hart's two-basic-land search onto the battlefield
// untapped. All four parts are costs, paid as the ability is activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c2550f1a-b662-43e7-a0b2-843025739a8f",
		Name:         "Dreamscape Artist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}, {T}, Discard a card, Sacrifice a land: Search your library for up to two basic land cards, put them onto the battlefield, then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Lands: 2},
			Cost:    effects.Plus(effects.ManaCost("{2}{U}"), effects.TapCost(), effects.DiscardACard(), effects.B08SacrificeALand()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: effects.IsBasicLand,
					Dest:      game.ZoneBattlefield,
					Limit:     2,
					Shuffle:   true,
					Reason:    "Dreamscape Artist — up to two basic lands",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
