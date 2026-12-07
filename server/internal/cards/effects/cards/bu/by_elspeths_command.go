package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// By Elspeth's Command — Enchantment {2}{W} (Alchemy: The Brothers' War;
// S8-27, #6479):
//
//	"At the beginning of combat on your turn, choose one that wasn't chosen
//	 during your last combat —
//	 • Up to one target Soldier perpetually gets +1/+1 and gains flying.
//	 • Choose a Soldier card in your hand. It perpetually gets +1/+1 and
//	   gains vigilance.
//	 • Create a 1/1 colorless Soldier artifact creature token."
//
// The mode memory is game.ModeMemoryLastCombat: the bullet chosen during
// your previous combat phase is withheld, per object (CR 400.7). The
// perpetual changes are S7-04's; the hand pick is hidden from the table.
func init() {
	pick := effects.Gap7ChooseInHand("choose-cards/by-elspeths-command-soldier",
		"By Elspeth's Command — choose a Soldier card in your hand; it perpetually gets +1/+1 and gains vigilance",
		func(c game.Card) bool { return c.HasSubtypeWord("Soldier") },
		func(g *game.Game, id uuid.UUID) error {
			if err := g.PerpetuallyModifyForEffect(id, "By Elspeth's Command", game.ModifyPTMod(1, 1)); err != nil {
				return err
			}
			return g.GainKeywordPerpetuallyForEffect(id, "vigilance")
		})
	combat := effects.On(game.EventStepBegan, effects.StepBegan(game.StepBeginCombat, true),
		"By Elspeth's Command — choose one that wasn't chosen during your last combat",
		func(*game.Game, *game.StackItem) error { return nil })
	combat.Modes = effects.ChooseOneNotChosenDuringYourLastCombat(
		effects.ModeDoing("Up to one target Soldier perpetually gets +1/+1 and gains flying.",
			effects.TargetPermanent("up to one target Soldier", effects.HasSubtype("Soldier")).WithCount(0, 1),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(1, 1)); err != nil {
					return err
				}
				return ctx.Game.GainKeywordPerpetuallyForEffect(t.ID, "flying")
			}),
		effects.ModeDoing("Choose a Soldier card in your hand. It perpetually gets +1/+1 and gains vigilance.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error { return pick(ctx.Game, item) }),
		effects.ModeDoing("Create a 1/1 colorless Soldier artifact creature token.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateToken{Template: effects.TokenCard("1/1 colorless Soldier artifact"), N: 1}.Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "7186ddbc-3db1-48ce-a3bc-8cd025120db4",
		Name:         "By Elspeth's Command",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{combat},
	})
}
