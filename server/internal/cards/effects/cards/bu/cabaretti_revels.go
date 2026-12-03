package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cabaretti Revels — Enchantment {1}{R}{G} (Alchemy: Streets of New
// Capenna, S82 GAP7 batch f111, #6479):
//
//	"Whenever you cast a creature spell, seek a creature card with lesser
//	 mana value, then put it onto the battlefield."
//
// "Lesser" is compared with the spell just cast, read as the trigger
// resolves. The creature goes straight from the library onto the
// battlefield (seek.go, seam S7-03).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b39247c-7b4b-482a-ab52-b45270658eda",
		Name:         "Cabaretti Revels",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Creature(), "Cabaretti Revels — seek a creature card with lesser mana value and put it onto the battlefield",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					if ctx.Item.Trigger == nil {
						return nil
					}
					mv := effects.SpellManaValueForEffect(ctx.Game, ctx.Item.Trigger.Event.CardID)
					return effects.S82F111SeekOnto(ctx, func(c game.Card) bool {
						return c.IsCreature() && c.ManaValue() < mv
					}, 1, game.ZoneEntryOptions{})
				}))),
		},
	})
}
