package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fuel Tank Feaster — Creature — Ooze Druid {1}{G}, 1/3 (Alchemy: Aetherdrift
// remix, S82 GAP7 f203, #6479):
//
//	"At the beginning of your first main phase, a random creature card with the
//	 greatest mana value among creature cards in your hand perpetually gains
//	 "This spell costs {1} less to cast."
//	 {T}: Add one mana of any color."
//
// The card is chosen by the keyed pick stream among the creature cards in your
// hand tied for the greatest mana value, and gains S7-04's perpetual cost
// reduction. With no creature card in hand nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "27eacfc1-d217-4e49-8007-902e5932b260",
		Name:         "Fuel Tank Feaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourPrecombatMain("Fuel Tank Feaster — a random creature card with the greatest mana value among creature cards in your hand perpetually gains \"This spell costs {1} less to cast.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					id := effects.RandomGreatestManaValueCreatureInHand(ctx, ctx.Controller())
					return effects.PerpetuallyModifyCard(ctx, id, game.PerpetualCostLessMod(1))
				}))),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color.",
		}},
	})
}
