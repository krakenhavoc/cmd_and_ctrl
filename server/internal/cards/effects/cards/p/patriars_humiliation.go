package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Patriar's Humiliation — Instant {W} (Alchemy: Baldur's Gate, S82 GAP7
// f114, #6479):
//
//	"Target creature perpetually loses all abilities, then Patriar's
//	 Humiliation deals damage to it equal to the number of creatures you
//	 control."
//
// The loss is a perpetual change to the card (S7-04, game/perpetual.go):
// a CR 613.1f removal in layer 6 on the battlefield, and no abilities of
// its own in any other zone afterwards. It applies first, so a creature
// that would have prevented the damage or had indestructible no longer
// does. The count is taken as the damage is dealt (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4246dd1b-3d02-4142-8496-61ae3da9ce68",
		Name:         "Patriar's Humiliation",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerRestrict},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.LoseAllAbilitiesMod()); err != nil {
				return err
			}
			n := 0
			for _, c := range ctx.Game.Battlefield.Cards {
				if c.Controller == ctx.Controller() && c.IsCreature() {
					n++
				}
			}
			if n == 0 {
				return nil
			}
			return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: n}.Apply(ctx)
		},
	})
}
