package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Suspicious Nanny — Creature — Human Spy Rigger {4}{U}, 3/4 (Unstable,
// S82 GAP7 f150, #6479):
//
//	"Whenever this creature deals combat damage to a player, it reassembles
//	 target Contraption that player controls. (Gain control of it and move it
//	 onto one of your sprockets.)"
//
// The target is chosen as the trigger goes on the stack, among the
// Contraptions the damaged player controls (ControlledByThatPlayer), and
// re-checked as it resolves (CR 608.2b). Reassembling is the engine's
// (game.ReassembleContraptionForEffect, contraptions_reassemble.go): you
// choose one of your sprockets and gain control of the Contraption on it,
// for good. It is not assembling: nothing leaves a Contraption deck.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2be2b936-3899-4932-940e-7ec989607ec8",
		Name:         "Suspicious Nanny",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverThisDealsCombatDamageToAPlayer("Suspicious Nanny — reassemble target Contraption that player controls",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := ctx.ClauseTarget(0)
					if !ok {
						return nil
					}
					return g.ReassembleContraptionForEffect(ctx.Controller(), ctx.Source(), t.ID)
				}),
				effects.ControlledByThatPlayer(effects.TargetPermanent("target Contraption that player controls", effects.Contraption()))),
		},
	})
}
