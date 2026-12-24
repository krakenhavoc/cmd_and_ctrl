package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Testament of Faith — Enchantment {W} (Odyssey, #5613):
//
//	"{X}: This enchantment becomes an X/X Wall creature with defender in addition
//	 to its other types until end of turn."
//
// Chimeric Staff's animation with the X the ability was activated for: the
// creature type and Wall (layer 4), defender (layer 6) and a base X/X (layer 7b),
// until end of turn. With X of 0 it is a 0/0 and dies as a state-based action.
// A second activation sets the base size again with a later timestamp.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc9587cb-1b06-44ee-9bd4-c7b6c9394d45",
		Name:         "Testament of Faith",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}: This enchantment becomes an X/X Wall creature with defender in addition to its other types until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{X}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				return effects.Cmdr2B13Animate(ctx, item.SourceCardID,
					"Testament of Faith — an X/X Wall creature with defender until end of turn", x, x, "Wall", nil, "defender")
			},
		}},
	})
}
