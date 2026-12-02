package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Diligent Farmhand — Creature — Human Druid {G}, 1/1 (Odyssey, S82 gap batch
// d013, #5613):
//
//	"{1}{G}, Sacrifice this creature: Search your library for a basic land
//	 card, put that card onto the battlefield tapped, then shuffle.
//	 If this card is in a graveyard, effects from spells named Muscle Burst
//	 count it as a card named Muscle Burst."
//
// The ramp is Wood Elves' search with a sacrifice cost. The graveyard clause
// is read by the spells it names: OldD013GraveyardCardsNamed counts a card with
// this oracle id as a card named Muscle Burst whenever Muscle Burst counts the
// cards of that name in all graveyards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     effects.OldD013DiligentFarmhandOracleID,
		Name:         "Diligent Farmhand",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, Sacrifice this creature: Search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.",
			Purpose: game.Purpose{Lands: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:        item.Controller,
					Predicate:     effects.IsBasicLand,
					Dest:          game.ZoneBattlefield,
					Limit:         1,
					Shuffle:       true,
					TappedOnEntry: true,
					Source:        item.SourceCardID,
					Reason:        "Diligent Farmhand — a basic land card",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
