package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Verduran Enchantress — Creature — Human Druid {1}{G}{G}, 0/2
// (EDHREC rank 2317):
//
//	"Whenever you cast an enchantment spell, you may draw a card."
//
// The original enchantress. Mesa Enchantress's trigger in green: the
// spell's type is read off the stack (enchantmentSpellCastByYou),
// "you may" is the prompt, and the draw resolves before the
// enchantment does (LIFO), as in paper.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd98a31b-cc7e-43f9-982e-109ad9850908",
		Name:         "Verduran Enchantress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.OptionalDraw(effects.On(game.EventCast, effects.EnchantmentSpellCastByYou, "Verduran Enchantress — draw a card", effects.Do(effects.DrawCards{N: 1})), "Verduran Enchantress — draw a card?", 1),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsEnchantment, Draws: 1}),
		},
	})
}
