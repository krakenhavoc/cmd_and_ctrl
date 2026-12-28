package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nightclub Bouncer — Creature — Human Rogue {2}{U}{U}, 2/3 (Alchemy: Streets
// of New Capenna, S82 GAP7 f129, #6479):
//
//	"Flash
//	 When this creature enters, return target nonland permanent an opponent
//	 controls to its owner's hand. It perpetually gains 'This spell costs {2}
//	 more to cast.'"
//
// The perpetual grant is a bundle with a self cost modifier (S7-04, ADR 0093):
// it goes on only if the card really reached a hand (a token bounced ceases to
// exist, CR 111.7, and gets nothing), and it prices the card at {2} more
// whenever it is cast from then on.
//
// No simplification.
func init() {
	const key = "nightclub-bouncer/costs-2-more"
	tail := effects.CardTail("nightclub-bouncer/costs-2-more", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
		}
		return nil
	})
	effects.Register(effects.Spec{
		OracleID:        "652634e0-69d1-4e2f-88c7-d1a3dd2c4a2e",
		Name:            "Nightclub Bouncer",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Grants: []effects.AbilityGrant{{
			Key:               key,
			SelfCostModifiers: []game.CostModifier{effects.CostsMore(2, "This spell costs {2} more to cast.")},
			Text:              "This spell costs {2} more to cast.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Nightclub Bouncer — return target nonland permanent an opponent controls to its owner's hand; it perpetually gains \"This spell costs {2} more to cast.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetCard {
						return nil
					}
					return effects.BounceToHand{Target: t.ID, ThenTail: ctx.ItemTail(tail)}.Apply(ctx)
				}),
				effects.TargetPermanent("target nonland permanent an opponent controls", effects.Nonland(), effects.OpponentControls())), game.Purpose{RemovesByBounce: true}),
		},
	})
}
