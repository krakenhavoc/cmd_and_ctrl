package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aphetto Runecaster — Creature — Human Wizard {3}{U}, 2/3 (Scourge, S82
// older-set gap d025, #5608):
//
//	"Whenever a permanent is turned face up, you may draw a card."
//
// Roshan's watch on the turn-face-up event, but for any permanent whoever
// controls it; the draw is optional and asked as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "949eb86a-94b2-4c9f-8040-f4ad8e1a7e33",
		Name:         "Aphetto Runecaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(
				effects.On(game.EventTurnedFaceUp, effects.OldD025APermanentWasTurnedFaceUp,
					"Aphetto Runecaster — you may draw a card",
					effects.Do(effects.DrawCards{N: 1})),
				"Aphetto Runecaster — draw a card?", 1),
		},
	})
}
