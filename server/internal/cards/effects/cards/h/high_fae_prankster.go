package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// High Fae Prankster — Creature — Faerie Rogue {2}{U}{B}, 1/4 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f132, #6479):
//
//	"Flying, deathtouch
//	 When High Fae Prankster enters, choose up to one —
//	 • Perpetually exchange target creature's base power with another target
//	   creature's base power.
//	 • High Fae Prankster perpetually has base power and toughness 4/1."
//
// A real "choose up to one" (Biblioplex Tomekeeper's shape). The exchange
// reads each creature's base power as it resolves (layer 7b's result, before
// counters and pumps: Card.BasePower) and then gives each card a perpetual
// base-power change to the other's value (S7-04), so both changes are
// computed before either is made. It does nothing unless both targets are
// still legal (CR 608.2b). The second bullet is the card's own perpetual
// base 4/1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "06a76355-ed01-4dba-97fd-26451aae78b6",
		Name:            "High Fae Prankster",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "deathtouch"},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventETB},
			AppliesTo: effects.B06SelfETB,
			Key:       "High Fae Prankster — choose up to one",
			Effect:    func(*game.Game, *game.StackItem) error { return nil },
			Modes: effects.ChooseN("Choose up to one", 0, 1,
				effects.ModeDoing("Perpetually exchange target creature's base power with another target creature's base power.",
					effects.Clauses(
						effects.TargetCreature("target creature"),
						effects.Distinct(effects.TargetCreature("another target creature")),
					),
					func(_ *game.StackItem, ctx *effects.Context, occ int) error {
						ts := ctx.ModeTargets(occ)
						if len(ts) != 2 || !ctx.IsTargetLegal(ts[0]) || !ctx.IsTargetLegal(ts[1]) {
							return nil
						}
						a, okA := ctx.Game.LookupCardForEffect(ts[0].ID)
						b, okB := ctx.Game.LookupCardForEffect(ts[1].ID)
						if !okA || !okB {
							return nil
						}
						pa, pb := a.BasePower(), b.BasePower()
						if err := effects.PerpetuallyModifyCard(ctx, ts[0].ID, game.SetBasePowerMod(pb)); err != nil {
							return err
						}
						return effects.PerpetuallyModifyCard(ctx, ts[1].ID, game.SetBasePowerMod(pa))
					}),
				effects.ModeDoing("High Fae Prankster perpetually has base power and toughness 4/1.", nil,
					func(_ *game.StackItem, ctx *effects.Context, _ int) error {
						if ctx.Item == nil || ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
							return nil
						}
						return effects.PerpetuallyModifyCard(ctx, ctx.Source(), game.SetBasePTMods(4, 1)...)
					}),
			),
		}},
	})
}
