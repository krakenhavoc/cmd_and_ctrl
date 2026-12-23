package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mothers Yamazaki — Legendary Creature — Human Samurai {2}{R}{W}, 2/2 (Mystery
// Booster 2 playtest card, S82 gap batch d136, #5465):
//
//	"Partner with itself (When this enters, target player may put Mothers
//	 Yamazaki into their hand from their library, then shuffle. A Commander deck
//	 can include two of this card, and they can be your commanders.)
//	 As long as you control exactly two permanents named Mothers Yamazaki, the
//	 "legend rule" doesn't apply to them, and Samurai you control get +2/+2 and
//	 have vigilance and haste."
//
// "Partner with itself" is the partner-with entry trigger naming the card's own
// name (PartnerWith); the deck rules (internal/deck) read the word "itself" as the
// card's own name, pair two copies as commanders and allow two in the deck. The
// exemption is LegendRuleExemptYourNamedPair (CR 704.5j): the controller's own two
// permanents with the name while they control exactly two. The pump is one static
// per layer (7c and 6) over the controller's Samurai, active only while they control
// exactly two, so a third copy, or a lone one, switches it off.
//
// No simplification.
func init() {
	const name = "Mothers Yamazaki"
	samuraiWhileTwo := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller &&
			target.HasSubtype(source.TextSubtype("Samurai")) &&
			g.ControlsExactlyNamed(source.Controller, name, 2)
	}
	effects.Register(effects.Spec{
		OracleID:     "23b9a4af-e531-4897-9b3f-b944890c51a0",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.PartnerWith(name, name)},
		LegendRuleExemptions: []game.LegendRuleExemption{{
			Label: "As long as you control exactly two permanents named Mothers Yamazaki, the \"legend rule\" doesn't apply to them.",
			Whose: game.LegendRuleExemptYourNamedPair,
		}},
		Static: []game.StaticAbility{
			{
				Label:     "As long as you control exactly two permanents named Mothers Yamazaki, Samurai you control get +2/+2.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: samuraiWhileTwo,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power += 2
					c.Toughness += 2
				},
			},
			{
				Label:          "As long as you control exactly two permanents named Mothers Yamazaki, Samurai you control have vigilance and haste.",
				GrantsKeywords: []string{"vigilance", "haste"}, // #7498, ADR 0242
				Layer:          game.Layer6Ability,
				AppliesTo:      samuraiWhileTwo,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Abilities = append(c.Abilities, "vigilance", "haste")
				},
			},
		},
	})
}
