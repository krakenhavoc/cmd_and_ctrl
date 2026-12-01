package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guardian Angel — Instant {X}{W} (Limited Edition Alpha):
//
//	"Prevent the next X damage that would be dealt to any target this
//	 turn. Until end of turn, you may pay {1} any time you could cast an
//	 instant. If you do, prevent the next 1 damage that would be dealt to
//	 that permanent or player this turn."
//
// The first sentence is the charged X shield (CR 615.7). The second is a
// grant to the spell's controller until end of turn: the pay_to_prevent
// special action (game/pay_to_prevent.go, CR 116.2e's "any time you could
// cast an instant"), which pays {1} and adds a 1-damage shield to the same
// recipient, as often as they like. A permanent recipient that leaves the
// battlefield is a new object (CR 400.7), and the grant ends with it. A
// target gone by resolution means the spell does nothing (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a91ca69-e890-41dc-866b-3aabf10c9a9c",
		Name:         "Guardian Angel",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      game.Purpose{Answers: game.AnswerPrevent},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ts := ctx.LegalTargets()
			if len(ts) == 0 {
				return nil
			}
			target := ts[0].ID
			if err := (effects.PreventNextDamage{Target: target, Amount: ctx.X(), Label: "Guardian Angel: prevent the next X damage"}).Apply(ctx); err != nil {
				return err
			}
			ctx.Game.GrantPayToPreventThisTurnForEffect(ctx.Source(), item.Controller, target, 1, "{1}", "Guardian Angel: pay {1} to prevent the next 1 damage")
			return nil
		},
	})
}
