package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Obstinate Familiar — Creature — Lizard {R}, 1/1 (Odyssey, S82 gap batch d017,
// #5613):
//
//	"If you would draw a card, you may skip that draw instead."
//
// An optional replacement on each of the controller's draws (CR 614.1b, 614.10):
// skipping cancels that draw, so no card moves and nothing triggers off it
// (CR 614.6). Each draw of an instruction to draw several is asked on its own
// (CR 121.2).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fbfa8b3f-58a7-44ca-8c22-6747b56fdcb9",
		Name:         "Obstinate Familiar",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil && ev.DrawPlayer == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Optional: true,
			Label:    "Obstinate Familiar — skip that draw",
		}},
	})
}
