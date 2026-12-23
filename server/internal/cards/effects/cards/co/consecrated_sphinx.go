package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Consecrated Sphinx — 4/6 Creature — Sphinx for {4}{U}{U}:
//
//	"Flying. Whenever an opponent draws a card, you may draw two
//	cards."
//
// S19 sub-PR 6: an optional opponent-draws trigger. EventDrawCard
// fires per card, so an opponent's "draw three" queues three
// yes/no prompts for the Sphinx's controller — paper behaviour.
// Only opponents' draws count: the Sphinx's own two-card draws
// are the controller's and never re-trigger it (no loop).
// OptionalPrompt puts the "you may" in the controller's hands;
// "Yes" puts the trigger on the stack and the draw happens on
// resolution. The row declares what one opposing card pays (ADR 0243):
// two cards, on each opponent's draw.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "311a449d-dc74-46e6-9a47-6a597931f736",
		Name:            "Consecrated Sphinx",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.OptionalDraw(effects.WheneverAnOpponentDraws("Consecrated Sphinx — draw two cards", effects.Do(effects.DrawCards{N: 2})), "Consecrated Sphinx — draw two cards?", 2),
				game.Purpose{Fires: game.FiresOpponentDraw, Draws: 2}),
		},
	})
}
