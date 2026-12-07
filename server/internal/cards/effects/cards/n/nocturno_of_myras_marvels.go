package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nocturno of Myra's Marvels — Legendary Creature — Vampire Performer
// {2}{B}{B}, 2/2 (Unfinity):
//
//	"As Nocturno of Myra's Marvels enters, choose a word with five or more
//	 letters.
//	 Whenever you cast a spell with the chosen word in its rules text, you
//	 draw a card and you lose 2 life.
//	 Partner"
//
// S82 seam S8-35 (#6479, Q17 (a)): the word is letters only, five or more,
// and is matched case-insensitively and as a whole word against the
// spell's Oracle text (game.RulesTextHasWord). Before a word is chosen
// nothing triggers it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1f5f14de-eb42-42c0-a670-977bafccd7a9",
		Name:            "Nocturno of Myra's Marvels",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"partner"},
		AsEnters:        effects.ChooseWordAsEnters("Nocturno of Myra's Marvels — choose a word with five or more letters", 5),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				word := effects.ChosenWordOf(source)
				if ev.Actor != source.Controller || word == "" {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && game.RulesTextHasWord(&spell, word)
			}, "Nocturno of Myra's Marvels — you draw a card and you lose 2 life",
				effects.Do(effects.DrawCards{N: 1}, effects.GainLife{Amount: -2})),
		},
	})
}
