package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Invoke Prejudice — Enchantment {U}{U}{U}{U} (Legends, S82 OLD batch 879,
// #5639):
//
//	"Whenever an opponent casts a creature spell that doesn't share a color
//	 with a creature you control, counter that spell unless that player pays
//	 {X}, where X is its mana value."
//
// In the Eye of Chaos's counter-unless-pays trigger, narrowed to opponents'
// creature spells and to those sharing no colour with any creature the
// Enchantment's controller controls (a colourless spell shares none). The
// price is read off the spell on the stack, {X} announced included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "854ad486-0c59-4c57-9a76-ab1dff0ff37c",
		Name:         "Invoke Prejudice",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldB879InvokePrejudice("Invoke Prejudice — counter it unless that player pays {X}, where X is its mana value"),
		},
	})
}
