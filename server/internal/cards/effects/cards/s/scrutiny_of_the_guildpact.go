package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scrutiny of the Guildpact — Enchantment {1}{W} (Alchemy: Murders at Karlov
// Manor, S82 GAP8 g007, #6479):
//
//	"When Scrutiny of the Guildpact enters, you may choose a creature card in
//	 your hand. If you do, that card perpetually incorporates {W} and gains
//	 'When you cast this spell, create a 2/2 white and blue Detective creature
//	 token.'
//	 Multicolored creatures you control get +1/+1."
//
// Incorporate is S8-01's (the card's mana cost, colours and mana value
// follow). The gained trigger is a bundle this card registers (ADR 0093),
// granted perpetually and harvested from the stack when the card is cast; the
// Detective is its caster's and is made even if the spell is countered.
//
// No simplification.
func init() {
	const key = "scrutiny-of-the-guildpact/cast-detective"
	effects.Register(effects.Spec{
		OracleID:     "522ece61-0cdd-47d8-ba74-2e5e31888f62",
		Name:         "Scrutiny of the Guildpact",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — create a 2/2 white and blue Detective creature token",
					effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white and blue Detective"), N: 1})),
			},
			Text: "When you cast this spell, create a 2/2 white and blue Detective creature token.",
		}},
		Static: []game.StaticAbility{effects.B16Anthem(func(target *game.Card, g *game.Game, source *game.Card) bool {
			return effects.CreaturesYouControl(target, g, source) && effects.Multicolored()(g, source.Controller, *target)
		}, 1, 1)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Scrutiny of the Guildpact — you may choose a creature card in your hand; it perpetually incorporates {W} and gains \"When you cast this spell, create a 2/2 white and blue Detective creature token.\"",
				effects.Gap7MayChooseInHand("choose-cards/scrutiny-of-the-guildpact-grant", "Scrutiny of the Guildpact — you may choose a creature card in your hand",
					effects.Gap7CreatureCard, effects.Gap8IncorporateAndGrant("Scrutiny of the Guildpact", "{W}", key))),
		},
	})
}
