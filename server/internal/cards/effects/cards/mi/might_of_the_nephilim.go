package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Might of the Nephilim — Instant {1}{G} (Dissension, S82 OLD gap d072, #5598):
//
//	"Target creature gets +2/+2 until end of turn for each of its colors."
//
// The creature's colours are counted as the spell resolves (CR 608.2h: the
// number is fixed then, as Blessing of the Nephilim's static is not), so a
// colourless creature gets +0/+0 (CR 105.2c) and a creature that stopped being a
// legal target makes the spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4fda9b70-8da5-4292-b05a-0a0e5a2ad809",
		Name:         "Might of the Nephilim",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)), game.AnswerPump),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			c, ok := ctx.Game.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			seen := map[string]bool{}
			for _, col := range c.EffectiveColors() {
				if col != "" && col != "C" {
					seen[col] = true
				}
			}
			n := len(seen)
			if n == 0 {
				return nil
			}
			return effects.BoostUntilEOT{Target: id, Power: 2 * n, Toughness: 2 * n, Label: "Might of the Nephilim — +2/+2 for each of its colors"}.Apply(ctx)
		},
	})
}
