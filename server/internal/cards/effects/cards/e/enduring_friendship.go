package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Enduring Friendship — Enchantment Creature — Otter Glimmer {1}{U}{R}, 2/2
// (Alchemy: Duskmourn; S82 GAP7 batch f191, #6479):
//
//	"Double team
//	 Whenever you cast an instant or sorcery spell, creatures you control that
//	 are Otters and/or enchantments get +1/+1 until end of turn.
//	 When Enduring Friendship dies, if it was a creature, return it to the
//	 battlefield under its owner's control. It's an enchantment. (It's not a
//	 creature.)"
//
// The pump's set is locked as it resolves (CR 611.2c) and read through the
// layered view: a creature that is an Otter, an enchantment or both gets it
// (this card is an enchantment creature, so it pumps itself). The dies half is the Glimmer cycle's shared trigger (glimmer_return.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "62ad4969-a700-4d68-b518-d8bd6a45fa91",
		Name:            "Enduring Friendship",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()),
				"Enduring Friendship — creatures you control that are Otters and/or enchantments get +1/+1 until end of turn",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					otters := ctx.TextSubtypes("Otter")
					return effects.BoostUntilEOT{
						Match: func(_ *game.Game, you uuid.UUID, c game.Card) bool {
							if !c.IsCreature() || c.Controller != you {
								return false
							}
							for _, o := range otters {
								if c.HasSubtype(o) {
									return true
								}
							}
							return c.HasCardType("enchantment")
						},
						Power: 1, Toughness: 1, Label: "Enduring Friendship — +1/+1 until end of turn",
					}.Apply(ctx)
				}))),
			effects.WhenThisDiesReturnItAsAnEnchantment("Enduring Friendship"),
		},
	})
}
