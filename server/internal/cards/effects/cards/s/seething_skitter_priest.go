package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Seething Skitter-Priest — Creature — Phyrexian Cleric {2}{W}{B}, 3/3
// (Alchemy: Phyrexia, S82 GAP7 f128, #6479):
//
//	"Toxic 1
//	 When Seething Skitter-Priest enters, creatures you control and creature
//	 cards in your hand perpetually gain 'When this creature dies, create a
//	 1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and
//	 "This creature can't block."'"
//
// The gained ability is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04) to each creature on the battlefield (the Priest itself
// included, which is one of them) and each creature card in the hand as the
// trigger resolves. The dies trigger is the creature's own wherever it is a
// permanent; the Mite is the printed token.
//
// No simplification.
func init() {
	const key = "seething-skitter-priest/mite-on-death"
	effects.Register(effects.Spec{
		OracleID:        "4bf31a78-a190-4b18-a8e5-529526b234d7",
		Name:            "Seething Skitter-Priest",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"toxic 1"},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				// #8834: the 1/1 Mite each creature given this row leaves is declared.
				effects.TriggerWithPurpose(effects.WhenThisDies("This creature — create a 1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and \"This creature can't block.\"",
					effects.Do(effects.CreateToken{Template: effects.PhyrexianMiteToken(), N: 1})),
					game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
			},
			Text: "When this creature dies, create a 1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and \"This creature can't block.\"",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Seething Skitter-Priest — creatures you control and creature cards in your hand perpetually gain a dies trigger that makes a Phyrexian Mite",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCreatures(ctx)
					ids = append(ids, effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return c.IsCreature() }, true, false, false)...)
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
