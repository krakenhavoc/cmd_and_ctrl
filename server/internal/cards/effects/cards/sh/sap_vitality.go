package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sap Vitality — Instant {B}{B} (Alchemy: Innistrad: Midnight Hunt; S82
// GAP7 batch f126, #6479):
//
//	"Sap Vitality deals 3 damage to target creature or planeswalker. Choose
//	 a creature card in your hand. It perpetually gets +3/+0."
//
// The damage is one instance (CR 120.1). The choice is made as the spell
// resolves, from the creature cards then in hand, and is not a target; the
// card perpetually gets +3/+0 (S7-04), which stays with it in every zone.
// With no legal target the spell does nothing (CR 608.2b), so no card is
// chosen.
//
// No simplification.
func init() {
	choose := effects.Gap7ChooseInHand("choose-cards/gap7-f126-sap-vitality-pump",
		"Sap Vitality — choose a creature card in your hand; it perpetually gets +3/+0",
		effects.Gap7CreatureCard, effects.Gap7PerpetualMods("Sap Vitality", game.ModifyPTMod(3, 0)))
	effects.Register(effects.Spec{
		OracleID:     "b4cfcb3e-6f62-424f-b7c5-f9ba456e47c5",
		Name:         "Sap Vitality",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			if err := ctx.Game.DamageInstanceForEffect(func() error {
				return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 3}.Apply(ctx)
			}); err != nil {
				return err
			}
			return choose(ctx.Game, item)
		},
	})
}
