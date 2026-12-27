package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zoologist — Creature — Human Druid {3}{G}, 1/2 (Odyssey, #5613):
//
//	"{3}{G}, {T}: Reveal the top card of your library. If it's a creature card, put
//	 it onto the battlefield. Otherwise, put it into your graveyard."
//
// Call of the Wild's reveal (RevealTopThenPutIfMatch) behind a tap: a creature card
// goes onto the battlefield under your control, anything else into your graveyard
// (an ordinary move, not a mill); an empty library does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "878e4e3b-c546-4174-906e-6fe8e64d9d41",
		Name:         "Zoologist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{G}, {T}: Reveal the top card of your library. If it's a creature card, put it onto the battlefield. Otherwise, put it into your graveyard.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{3}{G}"), effects.TapCost()),
			Effect:  effects.OldB612RevealTopCreatureElseGraveyard,
		}},
	})
}
