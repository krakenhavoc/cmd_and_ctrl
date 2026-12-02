package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Warped Researcher — Creature — Human Wizard Mutant {4}{U}, 3/4 (Legions, #5609):
//
//	"Whenever a player cycles a card, this creature gains flying and shroud
//	 until end of turn."
//
// Stoic Champion's any-player cycle watch with a layer-6 grant of both
// keywords on the Researcher itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "069862f9-f051-40cc-84f2-c0208873a34c",
		Name:         "Warped Researcher",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCycle, effects.AnyPlayer, "Warped Researcher — this creature gains flying and shroud until end of turn",
				effects.OldD038ThisGainsFlyingAndShroudUntilEndOfTurn("Warped Researcher — flying and shroud until end of turn")),
		},
	})
}
