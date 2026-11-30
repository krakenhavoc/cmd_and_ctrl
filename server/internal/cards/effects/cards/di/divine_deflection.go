package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Divine Deflection — Instant {X}{W} (Avacyn Restored, S82 #5570):
//
//	"Prevent the next X damage that would be dealt to you and/or permanents
//	 you control this turn. If damage is prevented this way, Divine
//	 Deflection deals that much damage to any target."
//
// One CR 615.7 shield of X shared by you and every permanent you control,
// from any source (game.ModPreventFromSource with a charge, a protected
// player and ProtectTypes naming every permanent type, CR 110.4): each 1
// damage to any of them is prevented until X is spent, and when one
// instance's damage to several of them is more than what is left, you
// choose which damage the shield prevents (CR 615.7). The set is read as
// the damage would be dealt (CR 611.2c), so a permanent you gain control
// of later is covered. The CR 615.5 additional effect is owed once per
// damage instance with the amount prevented and has Divine Deflection deal
// that much to the target chosen as it was cast; nothing is dealt when
// nothing was prevented (CR 615.12's unpreventable damage included). X of
// 0 makes no shield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe4a9464-1581-40a3-a50f-fc4df8f91444",
		Name:         "Divine Deflection",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      effects.PreventsDamage(),
		Targets:      effects.TargetAny(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			to, ok := ctx.ClauseTarget(0)
			if !ok || ctx.X() < 1 {
				return nil
			}
			ctx.Game.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
				EffectSource:  ctx.Source(),
				Controller:    ctx.Controller(),
				ProtectPlayer: ctx.Controller(),
				ProtectTypes:  []string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"},
				Amount:        ctx.X(),
				Then:          effects.DealThatMuchToTheChosenTargetBody,
				To:            to.ID,
				Label:         "Divine Deflection — prevent the next damage to you and your permanents and deal that much",
			})
			return nil
		},
	})
}
