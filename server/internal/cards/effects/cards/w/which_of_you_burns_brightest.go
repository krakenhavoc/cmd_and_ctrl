package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Which of You Burns Brightest? — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f222, seam S7-19, #6479):
//
//	"When you set this scheme in motion, you may pay {X}. If you do, this
//	 scheme deals X damage to target opponent or planeswalker and each
//	 creature that player or that planeswalker's controller controls."
//
// The target is chosen as the ability is put on the stack (CR 603.3d) and X as
// it resolves (CR 608.2d), through MayPayX (Flameblast Dragon's shape). The
// damage is one instruction: the target and every creature its controller has
// take X together (CR 120.2), the scheme being the source (CR 314.7). A target
// gone by resolution is the engine's CR 608.2b re-check: nothing is paid.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a83d525a-164a-43d9-94a2-084a961a4208",
		Name:         "Which of You Burns Brightest?",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerHittingUntargetedPermanents(effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Which of You Burns Brightest? — pay {X} to deal X damage to target opponent or planeswalker and each creature its controller controls",
				whichOfYouBurnsBrightestAsk),
				effects.TargetOpponentOrPlaneswalker())),
		},
	})
}

func whichOfYouBurnsBrightestAsk(g *game.Game, item *game.StackItem) error {
	return effects.MayPayX{
		Cost:  "{X}",
		Label: "Which of You Burns Brightest?",
		Buys:  "deal X damage to the target and each creature its controller controls",
		Goal:  whichOfYouBurnsBrightestGoal,
		Unit:  game.PayAmountDamage,
		Then:  whichOfYouBurnsBrightestPaid,
	}.Apply(effects.NewContext(g, item))
}

// whichOfYouBurnsBrightestPaid is the paid half, keyed: X rides the prompt. An
// on-disk key: never renamed, never reused.
var whichOfYouBurnsBrightestPaid = effects.PayUnlessBranches("pay-unless/which-of-you-burns-brightest-x-damage",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		targets := ctx.LegalTargets()
		if len(targets) == 0 || r.Number <= 0 {
			return nil
		}
		return ctx.Game.DamageInstanceForEffect(func() error {
			for _, id := range effects.F222WhichOfYouBurnsBrightestVictims(ctx.Game, targets[0].ID) {
				if err := (effects.DealDamage{Source: ctx.Source(), Target: id, Amount: r.Number}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	}, nil)

// whichOfYouBurnsBrightestGoal is the X a bot pays: everything it can at an
// opponent (or at a planeswalker an opponent controls), nothing at itself.
func whichOfYouBurnsBrightestGoal(ctx *effects.Context, ceiling int) int {
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return 0
	}
	you := ctx.Controller()
	id := targets[0].ID
	if p := ctx.Game.PlayerByIDForEffect(id); p != nil {
		if !ctx.Game.IsOpponent(you, p.ID) {
			return 0
		}
		return ceiling
	}
	if c, ok := ctx.Game.LookupCardForEffect(id); ok && ctx.Game.IsOpponent(you, c.Controller) {
		return ceiling
	}
	return 0
}
