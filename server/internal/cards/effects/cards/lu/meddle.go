package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Meddle — Instant {1}{U} (Mirage, S82 OLD gap c025, #5633):
//
//	"If target spell has only one target and that target is a creature, change
//	 that spell's target to another creature."
//
// Any spell may be targeted; the condition is read as Meddle resolves. The
// change is Bolt Bend's RetargetChangeOne with the new target limited to a
// creature (Silver Wyvern's NewTargetCreature). It is mandatory, and with no
// other creature the spell's legal target stays as it is (CR 115.7a). A spell
// with two targets, or one whose single target is not a creature, is left
// alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "67d6fbcb-2df7-4b5a-8464-158f6b720a2e",
		Name:         "Meddle",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect | game.AnswerRemove, Targets: game.ForTargets(effects.RedirectsTarget(0))}, // #6764: a redirect, not a counter
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			if !effects.TargetsOnlyACreature()(ctx.Game, ctx.Controller(), game.Card{InstanceID: item.Targets[0].ID}) {
				return nil
			}
			return effects.ChangeTargets{
				StackID:           item.Targets[0].ID,
				Policy:            game.RetargetChangeOne,
				Reason:            "Meddle — change the target to another creature",
				NewTargetCreature: true,
			}.Apply(ctx)
		},
	})
}
