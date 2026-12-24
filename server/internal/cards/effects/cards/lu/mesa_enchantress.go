package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mesa Enchantress — Creature — Human Druid {1}{W}{W}, 0/2 (EDHREC
// rank 811):
//
//	"Whenever you cast an enchantment spell, you may draw a card."
//
// The enchantress engine. Beast Whisperer's cast trigger with the
// type swapped and a "you may": the spell's type is read off the
// stack, and the draw resolves before the enchantment does (LIFO),
// as in paper.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8f4b8a19-72f4-48ed-ac05-62a7c7525797",
		Name:         "Mesa Enchantress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.OptionalDraw(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && spell.IsEnchantment()
			}, "Mesa Enchantress — draw a card", effects.Do(effects.DrawCards{N: 1})), "Mesa Enchantress — draw a card?", 1),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsEnchantment, Draws: 1}),
		},
	})
}
