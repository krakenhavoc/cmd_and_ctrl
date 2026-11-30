package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sindbad — Creature — Human {1}{U}, 1/1 (Arabian Nights, S82 OLD batch 891,
// #5641):
//
//	"{T}: Draw a card and reveal it. If it isn't a land card, discard it."
//
// Fa'adiyah Seer's draw with a registered continuation, shared through
// DrawRevealDiscardNonlandEffect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc81069b-b2cf-44b3-98fc-45bb24b815cb",
		Name:         "Sindbad",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Draw a card and reveal it. If it isn't a land card, discard it.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  effects.DrawRevealDiscardNonlandEffect(sindbadDrew),
		}},
	})
}

// sindbadDrew is the rest of the sentence, after the draw. An on-disk key.
var sindbadDrew = effects.DrawRevealDiscardNonlandThen("old-b891/sindbad-drew", "Sindbad — the drawn card")
