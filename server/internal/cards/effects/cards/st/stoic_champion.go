package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stoic Champion — Creature — Human Soldier {W}{W}, 2/2 (Legions, #5609):
//
//	"Whenever a player cycles a card, this creature gets +2/+2 until end of turn."
//
// Astral Slide's any-player cycle watch (typecycling included, CR 702.29f)
// with a pump on the Champion itself. Each cycling is its own trigger, so two
// cyclings make +4/+4.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1203a80f-11ac-46ed-aa2a-5a6782b6303d",
		Name:         "Stoic Champion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCycle, effects.AnyPlayer, "Stoic Champion — this creature gets +2/+2 until end of turn",
				effects.ThisGetsUntilEndOfTurn(2, 2, "Stoic Champion — +2/+2 until end of turn")),
		},
	})
}
