package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wingbright Thief — Enchantment Creature — Bird Glimmer {W}{U}, 2/2 (Alchemy:
// Duskmourn, S82 GAP8 g007, #6479):
//
//	"Flying
//	 When Wingbright Thief enters, target opponent reveals each nonland card
//	 in their hand. You choose one of them. That card perpetually gains 'When
//	 you cast this spell, each opponent draws a card and gains 3 life.'"
//
// Only the nonland cards are revealed. The pick is the controller's choice
// (not a target). The gained trigger is a bundle this card registers (ADR
// 0093), granted perpetually (S7-04) and harvested from the stack when the card
// is cast; "you" is its caster, so "each opponent" is the caster's opponents
// (the Thief's controller among them).
//
// No simplification.
func init() {
	const key = "wingbright-thief/cast-gift"
	then := effects.Gap7FirstPickThen("choose-cards/wingbright-thief-grant", func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, "Wingbright Thief", game.GrantAbilitiesMod(key))
	})
	effects.Register(effects.Spec{
		OracleID:        "c70b2c10-f567-4493-9ce6-768f7362ec96",
		Name:            "Wingbright Thief",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — each opponent draws a card and gains 3 life", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, opp := range ctx.Opponents() {
						if err := (effects.DrawCards{Player: opp, N: 1}).Apply(ctx); err != nil {
							return err
						}
						if err := (effects.GainLife{Player: opp, Amount: 3}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
			},
			Text: "When you cast this spell, each opponent draws a card and gains 3 life.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Wingbright Thief — target opponent reveals each nonland card in their hand; you choose one; it perpetually gains \"When you cast this spell, each opponent draws a card and gains 3 life.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.TargetedPlayer(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.Gap8RevealChooseFromHand(ctx, opp, "Wingbright Thief — choose a nonland card", "Wingbright Thief", effects.Gap8NonlandCard, then)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
