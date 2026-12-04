package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Live Only Because I Will It — Scheme (Duskmourn Commander, GAP7 batch
// f217, seam S7-19, #6479):
//
//	"When you set this scheme in motion, you may redistribute any number of
//	 life totals. (Each affected player or team gets one of those life totals
//	 back.)"
//
// Reverse the Sands' redistribution prompt (game/redistribute_life.go): the
// archenemy chooses any number of players (none is a legal answer, which is
// the "may" declined) and hands the chosen totals back out among them, each
// total to one player. Each new total is set by gaining or losing the
// difference (CR 119.5); a player who can't gain life can't receive a higher
// total, nor one who can't lose life a lower one. There are no teams at this
// table (Two-Headed Giant is out of scope).
//
// No simplification.
func init() {
	const name = "You Live Only Because I Will It"
	effects.Register(effects.Spec{
		OracleID:     "69f04874-a3ab-4cc9-a685-01168d58ea06",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — you may redistribute any number of life totals",
				func(g *game.Game, item *game.StackItem) error {
					g.AskRedistributeLifeForEffect(item.Controller, item.SourceCardID,
						name+" — you may redistribute any number of life totals")
					return nil
				}),
		},
	})
}
