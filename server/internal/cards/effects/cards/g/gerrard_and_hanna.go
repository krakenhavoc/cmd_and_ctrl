package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gerrard and Hanna — Legendary Creature — Human Soldier Artificer {3}{W}, 3/4
// (Unknown Event, S82 gap7 batch f058, #6479):
//
//	"Whenever Gerrard and Hanna attacks, you gain 1 life for each card in target
//	 opponent's hand. Then, choose one —
//	 • Return target artifact or enchantment card from your graveyard to your hand.
//	 • Tap up to one target creature."
//
// One modal triggered ability (CR 700.2). The engine puts a target clause on a
// mode, never beside the modes, so each bullet carries the target opponent as its
// first clause and its own target as its second; both are chosen as the ability
// goes on the stack (CR 603.3c), as the bullet is. The life is counted off the
// opponent's hand as the ability resolves, before the bullet's instruction.
//
// No simplification.
func init() {
	opp := func() *game.TargetSpec { return effects.TargetPlayer("target opponent", effects.Opponent()) }
	trigger := effects.WheneverThisAttacks("Gerrard and Hanna — you gain 1 life for each card in target opponent's hand, then choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	trigger.Modes = effects.ChooseOne(
		effects.ModeDoing("Gain 1 life for each card in target opponent's hand. Then return target artifact or enchantment card from your graveyard to your hand.",
			effects.Clauses(opp(), effects.TargetCardInGraveyard("target artifact or enchantment card in your graveyard",
				effects.YouOwn(), effects.Or(effects.Artifact(), effects.Enchantment()))),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				ts := ctx.ModeTargets(occ)
				if err := f058GainLifePerCardInHand(ctx, ts); err != nil {
					return err
				}
				if len(ts) < 2 || !ctx.IsTargetLegal(ts[1]) || ts[1].Kind != game.TargetCard {
					return nil
				}
				return effects.ReturnFromGraveyard{Target: ts[1].ID, Dest: game.ZoneHand}.Apply(ctx)
			}),
		effects.ModeDoing("Gain 1 life for each card in target opponent's hand. Then tap up to one target creature.",
			effects.Clauses(opp(), effects.TargetCreature("up to one target creature").WithCount(0, 1)),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				ts := ctx.ModeTargets(occ)
				if err := f058GainLifePerCardInHand(ctx, ts); err != nil {
					return err
				}
				if len(ts) < 2 || !ctx.IsTargetLegal(ts[1]) || ts[1].Kind != game.TargetCard {
					return nil
				}
				return effects.TapTarget{Target: ts[1].ID}.Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "230190e0-806d-42f8-b1da-977b796c87a9",
		Name:         "Gerrard and Hanna",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

// f058GainLifePerCardInHand is the shared first sentence: "you gain 1 life for each
// card in target opponent's hand", the target being the first clause of the bullet.
func f058GainLifePerCardInHand(ctx *effects.Context, ts []game.TargetRef) error {
	if len(ts) == 0 || ts[0].Kind != game.TargetPlayer || !ctx.IsTargetLegal(ts[0]) {
		return nil
	}
	p := ctx.Game.PlayerByIDForEffect(ts[0].ID)
	if p == nil || p.Hand == nil {
		return nil
	}
	return effects.GainLife{Player: ctx.Controller(), Amount: p.Hand.Size()}.Apply(ctx)
}
