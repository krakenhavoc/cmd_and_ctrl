package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chromeshell Crab — Creature — Crab Beast {4}{U} 3/3 (Commander 2019, S82 older-set gap c007, #5517):
//
//	"Morph {4}{U}
//	 When this creature is turned face up, you may exchange control of target
//	 creature you control and target creature an opponent controls."
//
// Morph is the shared alternative cost; the face-up trigger is Ruthless Ripper's
// "turned face up" watch, optional and with two targets chosen as it goes on the
// stack (Daring Thief's exchange over two clauses): one creature you control and
// one an opponent controls. The exchange is all or nothing (CR 701.12a) and is
// skipped if either is no longer a legal target on resolution.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "8cbac2e8-5755-433b-9f42-7fd5c214aab3",
		Name:             "Chromeshell Crab",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Chromeshell Crab — you may exchange control of target creature you control and target creature an opponent controls",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						mine, ok := ctx.ClauseTarget(0)
						if !ok {
							return nil
						}
						theirs, ok := ctx.ClauseTarget(1)
						if !ok {
							return nil
						}
						return effects.ExchangeControl{A: mine.ID, B: theirs.ID, Label: "Chromeshell Crab — exchange control"}.Apply(ctx)
					}),
				effects.Clauses(
					effects.TargetCreature("target creature you control", effects.YouControl()),
					effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
				)),
				"Chromeshell Crab — exchange control?"),
		},
	})
}
