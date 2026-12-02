package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mephit's Enthusiasm — Sorcery {1}{R} (Alchemy: Baldur's Gate, S82 GAP7
// f114, #6479):
//
//	"This sorcery deals 4 damage to target creature or planeswalker. If
//	 excess damage was dealt this way, note that excess damage, then you
//	 get a one-time boon with "When you cast a creature spell, it
//	 perpetually gets +X/+0, where X is the noted number.""
//
// The excess is CR 120.10's: beyond lethal damage for a creature, beyond
// loyalty for a planeswalker, read after the damage so a prevention
// shield lowers it (S82MomB12DealDamageWithExcess). The noted number
// rides the boon itself (game.CreateEmblemWithNumberForEffect), and the
// boon's one trigger reads it as it triggers, so two boons from two
// castings keep their own numbers. The +X/+0 is a perpetual change to the
// creature spell's card (S7-04). No excess, no boon.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9dfd90a0-ae14-4424-96e1-8f6d317140b9",
		Name:         "Mephit's Enthusiasm",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 4)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			excess, err := effects.S82MomB12DealDamageWithExcess(ctx, t.ID, 4)
			if err != nil || excess <= 0 {
				return err
			}
			return ctx.Game.CreateEmblemWithNumberForEffect(ctx.Controller(), item.SourceCardID, excess)
		},
		Emblem: &effects.EmblemSpec{
			Label: "Mephit's Enthusiasm boon",
			Text:  "When you cast a creature spell, it perpetually gets +X/+0, where X is the noted number.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.BoonCreatureSpellPerpetualPT("Mephit's Enthusiasm boon — that creature perpetually gets +X/+0", 0, 0, true),
			},
		},
	})
}
