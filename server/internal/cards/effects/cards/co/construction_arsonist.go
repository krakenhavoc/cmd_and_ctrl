package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Construction Arsonist — Creature — Goblin Rogue Wizard {1}{R}, 2/2
// (Alchemy: Murders at Karlov Manor, S82 GAP8 g005, #6479):
//
//	"When Construction Arsonist enters, you may choose an instant or sorcery
//	 card in your hand. If you do, that card perpetually incorporates {R} and
//	 gains "When you cast this spell, it deals 2 damage to each opponent."
//	 Whenever you cast a multicolored spell, Construction Arsonist gets +1/+1
//	 until end of turn for each of that spell's colors."
//
// Incorporate is S8-01's (the card's cost, mana value and colours follow).
// The gained ability is a bundle this card registers (ADR 0093); a spell on
// the stack reads it from the card's perpetual grants, so it triggers from
// any zone the card is cast from, and the spell is the source of the damage.
// The colour count is read as the pump trigger is put on the stack, from the
// spell as it is (its incorporated colours included).
//
// No simplification.
func init() {
	const key = "construction-arsonist/cast-damage"
	effects.Register(effects.Spec{
		OracleID:     "36187467-1940-483b-a0fb-d5647d6808aa",
		Name:         "Construction Arsonist",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — it deals 2 damage to each opponent",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DamageToEachOpponent(g, item, 2)
					}),
			},
			Text: "When you cast this spell, it deals 2 damage to each opponent.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Construction Arsonist — you may choose an instant or sorcery card in your hand; it perpetually incorporates {R} and gains a cast trigger that deals 2 damage to each opponent",
				effects.Gap7MayChooseInHand("choose-cards/construction-arsonist-incorporate",
					"Construction Arsonist — you may choose an instant or sorcery card in your hand",
					func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() },
					effects.Gap8IncorporateAndGrant("Construction Arsonist", "{R}", key))),
			effects.Gap8WheneverYouCastAMulticoloredSpell("Construction Arsonist — gets +1/+1 until end of turn for each of that spell's colors",
				func(g *game.Game, item *game.StackItem) error {
					n := item.Params.Amount
					if n <= 0 {
						return nil
					}
					return effects.ThisGetsUntilEndOfTurn(n, n, "Construction Arsonist")(g, item)
				}),
		},
	})
}
