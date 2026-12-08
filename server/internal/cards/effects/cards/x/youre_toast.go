package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You're Toast! — Instant {2}{W} (S82 GAP10 seam S10-21, #6479):
//
//	"Exile target nonland permanent. Its controller manifests bread. (They
//	 look at the top two cards of their library and put one into their
//	 graveyard and the other onto the battlefield face down as a Food
//	 artifact with "{2}, {T}, Sacrifice this artifact: You gain 3 life." It
//	 can't be turned face up. It's bread.)"
//
// Reality Shift's shape: the permanent's controller is read before the
// exile, and that player manifests bread (game.ManifestBreadForEffect,
// S10-21): the listed face-down body is a noncreature Food artifact whose
// only text is the Food token's ability, and it can't be turned face up.
// An illegal target at resolution does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     YoureToastOracleID,
		Name:         "You're Toast!",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || !ctx.IsTargetLegal(item.Targets[0]) {
				return nil
			}
			c, ok := ctx.Game.LookupCardForEffect(item.Targets[0].ID)
			if !ok {
				return nil
			}
			controller := c.Controller
			if err := (effects.ExileTarget{Target: c.InstanceID}).Apply(ctx); err != nil {
				return err
			}
			return ctx.Game.ManifestBreadForEffect(controller, ctx.Source())
		},
	})
}

// YoureToastOracleID is the card's oracle_id.
const YoureToastOracleID = "c650d0ae-d63e-4647-89cb-360d853e9985"
