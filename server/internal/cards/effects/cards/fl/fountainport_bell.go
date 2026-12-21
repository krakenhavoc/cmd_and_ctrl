package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fountainport Bell — Artifact {1} (Bloomburrow, #4467):
//
//	"When this artifact enters, you may search your library for a basic
//	 land card, reveal it, then shuffle and put that card on top.
//	 {1}, Sacrifice this artifact: Draw a card."
//
// The entry trigger is Campus Guide's search: optional, revealed,
// shuffled, then the card goes on top (a declined search does not look
// or shuffle). The draw is Aether Spellbomb's "{1}, Sacrifice this
// artifact: Draw a card", at instant speed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea4c5b8f-a5ff-47dd-8e47-5ae7b21926b4",
		Name:         "Fountainport Bell",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Fountainport Bell — search for a basic land card and put it on top", func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: effects.IsBasicLand,
					Dest:      game.ZoneLibrary,
					ToTop:     true,
					Limit:     1,
					Optional:  true,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Fountainport Bell — a basic land card",
				}.Apply(effects.NewContext(g, item))
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Sacrifice this artifact: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
