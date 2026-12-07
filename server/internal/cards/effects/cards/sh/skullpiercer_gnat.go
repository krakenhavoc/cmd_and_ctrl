package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skullpiercer Gnat — Creature — Phyrexian Insect {G}{U}, 1/1 (Alchemy:
// Phyrexia, S82 GAP8 g008, #6479):
//
//	"Flying
//	 Toxic 1
//	 Whenever Skullpiercer Gnat deals combat damage to a player, a random
//	 nonland card in that player's hand perpetually gains 'When you cast this
//	 spell, you get a poison counter.'"
//
// The pick comes from the effect's keyed random stream as the trigger
// resolves. The gained trigger is a bundle this card registers (ADR 0093),
// granted perpetually (S7-04) and harvested from the stack when the card is
// cast; "you" is its caster, who gets the poison counter.
//
// No simplification.
func init() {
	const key = "skullpiercer-gnat/cast-poison"
	effects.Register(effects.Spec{
		OracleID:        "673b732e-eddd-4086-b851-bca0a4e16eb3",
		Name:            "Skullpiercer Gnat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "toxic 1"},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — you get a poison counter", func(g *game.Game, item *game.StackItem) error {
					return g.AddPlayerCounterByForEffect(item.Controller, item.Controller, game.CounterPoison, 1)
				}),
			},
			Text: "When you cast this spell, you get a poison counter.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Skullpiercer Gnat — a random nonland card in that player's hand perpetually gains \"When you cast this spell, you get a poison counter.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.Gap8RandomCardInHandGains(ctx, item.Trigger.Event.Target, effects.Gap8NonlandCard, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
