package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Molten Influence — Instant {1}{R} (Odyssey, S82 gap batch d017, #5613):
//
//	"Counter target instant or sorcery spell unless its controller has Molten
//	 Influence deal 4 damage to them."
//
// The spell's controller is asked as this resolves (CR 118.12): taking the 4
// damage, dealt by Molten Influence through the ordinary damage path, buys off
// the counter; declining counters the spell.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d955a26a-d474-4dff-9eba-69fcfe92d8ae",
		Name:         "Molten Influence",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, DamagesUntargetedPlayer: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			return ctx.Game.QueueCounterUnlessPaidForEffect(game.CounterUnlessPaidPrompt{
				StackItem: t.ID,
				Source:    ctx.Source(),
				Cost:      "have Molten Influence deal 4 damage to you",
				Action:    &game.PayAction{Kind: game.PayActionDamage, Count: 4},
				Question:  "Molten Influence — take 4 damage or your spell is countered",
			})
		},
	})
}
