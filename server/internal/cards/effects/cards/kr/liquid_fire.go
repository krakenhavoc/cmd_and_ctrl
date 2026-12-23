package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liquid Fire — Sorcery {4}{R}{R} (Odyssey, #5613):
//
//	"As an additional cost to cast this spell, choose a number between 0
//	 and 5.
//	 Liquid Fire deals X damage to target creature and 5 minus X damage
//	 to that creature's controller, where X is the chosen number."
//
// The number is chosen as the spell is cast (ChooseNumberCost, the
// announced X, bounded by XCeilingNumber(5)), so it is locked before
// anyone can respond and a copy keeps it (CR 707.10). Chandra's
// Outrage's body with the split read off X: "that creature's controller"
// is read before the damage, so a creature the X damage kills still has
// its controller hit, and a target that has become illegal stops the
// spell (CR 608.2b). X = 0 deals no damage to the creature (CR 120.8)
// and all 5 to its controller; X = 5 the reverse.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "867d603d-3aa4-4160-9112-a18f795f3d53",
		Name:           "Liquid Fire",
		Completeness:   effects.CompletenessFull,
		Purpose:        game.Purpose{DamagesUntargetedPlayer: true},
		AdditionalCost: effects.ChooseNumberCost(5),
		XCeiling:       effects.XCeilingNumber(5),
		Targets:        effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			victim, ok := ctx.Game.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			controller := victim.Controller
			x := min(max(ctx.X(), 0), 5)
			if err := (effects.DealDamage{Source: ctx.Source(), Target: id, Amount: x}).Apply(ctx); err != nil {
				return err
			}
			return effects.DealDamage{Source: ctx.Source(), Target: controller, Amount: 5 - x}.Apply(ctx)
		},
	})
}
