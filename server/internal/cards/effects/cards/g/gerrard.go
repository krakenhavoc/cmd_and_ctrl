package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gerrard — Vanguard (Vanguard series, hand -4, life +0):
//
//	"At the beginning of your draw step, draw an additional card."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), on its owner's draw step only; the card is drawn as the trigger
// resolves, after the turn's draw (CR 504.1). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ca9c2d92-5629-449c-9ff8-ff3df8de7275",
		Name:         "Gerrard",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginDrawStep, effects.ByYou, "Gerrard — draw an additional card",
				effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
