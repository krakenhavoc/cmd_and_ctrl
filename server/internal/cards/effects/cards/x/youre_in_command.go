package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You're in Command — Sorcery {1}{W} (Mystery Booster 2 playtest, S82 GAP7
// batch f237, seam S7-22, #6479):
//
//	"Choose target creature you own and control. That creature becomes your
//	 commander. Any other commanders you have are no longer your commander.
//	 (That creature starts with a commander tax of {0}.)"
//
// The designation is an attribute of the card (CR 903.3), so the creature
// keeps it through every zone change from now on: it returns to the command
// zone like any commander, its combat damage is commander damage, and its
// tax starts at {0} (the count of previous casts is cleared). Every other
// card that was its owner's commander stops being one, wherever it is. The
// target is checked as the spell resolves (CR 608.2b); with it gone, nothing
// changes. A token is never a commander (CR 903.3 designates a card), so a
// token target is not made one, and the rest of the sentence still happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2234989f-270e-4d4c-9800-4fbf3176939d",
		Name:         "You're in Command",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target creature you own and control", effects.Creature(), effects.YouOwn(), effects.YouControl()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					effects.BecomeOnlyCommander(ctx.Game, ctx.Controller(), t.ID)
				}
			}
			return nil
		},
	})
}
