package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Timmerian Fiends — Creature — Horror 1/1 {1}{B}{B} (Homelands, #5635):
//
//	"Remove this card from your deck before playing if you're not playing for
//	 ante.
//	 {B}{B}{B}, Sacrifice this creature: The owner of target artifact may ante
//	 the top card of their library. If that player doesn't, exchange ownership
//	 of that artifact and Timmerian Fiends. Put the artifact card into your
//	 graveyard and Timmerian Fiends from anywhere into that player's
//	 graveyard. This change in ownership is permanent."
//
// Ante text is inert on C2 (#5724, docs/adding-cards.md "Ante cards"): the
// first line is deck legality, and the owner's decision (2026-11-30, ADR
// 0229) is that "may ante" is always declined, so the exchange always
// happens. The exchange of ownership is CR 407.3's "change a card's owner"
// (game.ExchangeOwnershipAndPutIntoGraveyardsForEffect): the artifact and
// this card swap owners (CR 701.12a: only when both are still in the game),
// the artifact goes from the battlefield to its new owner's graveyard and
// Timmerian Fiends, from wherever it is, to its new owner's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2d2fab27-8793-4212-a512-c4f0c8c55eeb",
		Name:         "Timmerian Fiends",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}{B}{B}, Sacrifice this creature: Exchange ownership of target artifact and Timmerian Fiends. Put the artifact card into your graveyard and Timmerian Fiends from anywhere into that player's graveyard.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{B}{B}{B}"), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
					return nil
				}
				_, err := g.ExchangeOwnershipAndPutIntoGraveyardsForEffect(item.Controller, item.Targets[0].ID, item.SourceCardID)
				return err
			},
		}},
	})
}
