package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cliffside Market — Plane — Mercadia (Planechase Anthology, S82 gap7, #6479):
//
//	"When you planeswalk to Cliffside Market and at the beginning of your
//	 upkeep, you may exchange life totals with target player.
//	 Whenever chaos ensues, exchange control of two target permanents that share
//	 a card type."
//
// A plane (ADR 0216 §6). The first ability is one ability with two conditions
// (CR 901.11b, CR 901.6) whose "may" is the planar controller's, asked as it
// resolves (CR 603.5); the exchange is the engine's, so a player who can't gain
// or lose life gets nothing from it (CR 119.7, CR 119.8). The chaos ability
// (CR 311.7) is Role Reversal's: two distinct targets, the second sharing a type
// with the first, judged as it goes on the stack and again as it resolves
// (CR 608.2b); if either is illegal then, nothing is exchanged.
//
// No simplification.
func init() {
	lifeAbility := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Cliffside Market — you may exchange life totals with target player",
		effects.OldB880ExchangeLifeWithTargetPlayer)
	lifeAbility = effects.Optional(lifeAbility, "Cliffside Market — exchange life totals with the target player?")
	lifeAbility.Targets = effects.TargetPlayer("target player")
	chaos := effects.WheneverChaosEnsues("Cliffside Market — exchange control of two target permanents that share a card type",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			a, okA := ctx.ClauseTarget(0)
			b, okB := ctx.ClauseTarget(1)
			if !okA || !okB || len(ctx.LegalTargets()) != 2 {
				return nil
			}
			return effects.ExchangeControl{A: a.ID, B: b.ID, Label: "Cliffside Market — exchange control"}.Apply(ctx)
		})
	chaos.Targets = effects.Clauses(
		effects.TargetPermanent("target permanent"),
		effects.Distinct(effects.SharesAPermanentTypeWithTarget(effects.TargetPermanent("another target permanent that shares a card type with it"), 0)),
	)
	effects.Register(effects.Spec{
		OracleID:     "b21a71d7-f236-43e2-b576-0b5c9280f0cc",
		Name:         "Cliffside Market",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{lifeAbility, chaos},
	})
}
