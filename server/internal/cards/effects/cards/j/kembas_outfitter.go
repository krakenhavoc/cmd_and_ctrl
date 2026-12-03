package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kemba's Outfitter — Creature — Cat Artificer {W}, 2/1 (Alchemy: Phyrexia,
// S82 GAP7 f128, #6479):
//
//	"When Kemba's Outfitter enters, choose one —
//	 • Choose an Equipment card in your hand. It perpetually gains equip {1}.
//	 • Target Equipment you control perpetually gains equip {1}."
//
// The gained equip is an ability bundle this card registers (ADR 0093),
// granted perpetually (S7-04): it is the Equipment card's own from then on,
// so it has it when it is cast later and on the battlefield. The first bullet
// is a choice, hidden from the table; the second is a target, re-checked as
// the trigger resolves.
//
// No simplification.
func init() {
	const key = "kembas-outfitter/equip-1"
	pick := effects.Gap7ChooseInHand("choose-cards/kembas-outfitter-equip",
		"Kemba's Outfitter — choose an Equipment card in your hand; it perpetually gains equip {1}",
		func(c game.Card) bool { return c.HasSubtype("Equipment") },
		effects.Gap7PerpetualMods("Kemba's Outfitter", game.GrantAbilitiesMod(key)))
	enters := effects.WhenThisEnters("Kemba's Outfitter — choose one", func(*game.Game, *game.StackItem) error { return nil })
	enters.Modes = effects.ChooseOne(
		effects.ModeDoing("Choose an Equipment card in your hand. It perpetually gains equip {1}.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error { return pick(ctx.Game, item) }),
		effects.ModeDoing("Target Equipment you control perpetually gains equip {1}.",
			effects.TargetPermanent("target Equipment you control", effects.HasSubtype("Equipment"), effects.YouControl()),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(key))
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "cbf8d277-35b7-4047-b17e-677a73c874f2",
		Name:         "Kemba's Outfitter",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       key,
			Activated: []effects.ActivatedAbility{effects.EquipAbility("{1}")},
			Text:      "Equip {1}",
		}},
		Triggered: []game.TriggeredAbility{enters},
	})
}
