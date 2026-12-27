package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Plans Mean Nothing — Scheme (Duskmourn Commander, GAP7 batch f218, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, any number of target players each
//	 discard their hands. Each opponent draws cards equal to the number of
//	 cards that player discarded minus one. Then if you discarded a card this
//	 way, draw seven cards."
//
// The targets are chosen as the ability goes on the stack and each is
// re-checked as it resolves (CR 608.2b). Every legal target discards their
// whole hand (nothing is chosen, so it is the random-order discard) and the
// count each discarded is recorded. Then each opponent of the archenemy, target
// or not, draws one fewer than they discarded (none for one who discarded
// nothing or one card). Last, the archenemy, if they were a target and
// discarded at least one card, draws seven. The draws read the counts recorded
// in the first step, so a madness offer a discard asks cannot reorder them
// (CR 608.2c).
//
// No simplification.
func init() {
	const name = "Your Plans Mean Nothing"
	record := func(p uuid.UUID) string { return "your-plans-mean-nothing/discarded/" + p.String() }
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — any number of target players discard their hands; each opponent draws that many minus one; if you discarded, draw seven",
		effects.Do(
			effects.Instruction(func(ctx *effects.Context) error {
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetPlayer {
						continue
					}
					n, err := effects.DiscardWholeHand(ctx.Game, t.ID)
					if err != nil {
						return err
					}
					ctx.RecordStep(record(t.ID), nil, n)
				}
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				for _, seat := range effects.ApnapLivingSeats(ctx.Game) {
					if !ctx.Game.IsOpponent(ctx.Controller(), seat) {
						continue
					}
					if n := ctx.StepRecord(record(seat)).N() - 1; n > 0 {
						if err := (effects.DrawCards{Player: seat, N: n}).Apply(ctx); err != nil {
							return err
						}
					}
				}
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if ctx.StepRecord(record(ctx.Controller())).N() > 0 {
					return effects.DrawCards{Player: ctx.Controller(), N: 7}.Apply(ctx)
				}
				return nil
			}),
		))
	trigger.Targets = effects.TargetPlayer("any number of target players").WithCount(0, 4)
	effects.Register(effects.Spec{
		OracleID:     "c8e9c6f8-81b6-413e-a7ae-a9fed19f4fa5",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 7},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}
