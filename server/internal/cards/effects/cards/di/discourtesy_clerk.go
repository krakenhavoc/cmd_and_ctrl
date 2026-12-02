package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Discourtesy Clerk — {3}{B} Creature — Vampire Employee 3/2 (Unfinity, S82
// #6479):
//
//	"When this creature enters, open an Attraction. (Put the top card of your
//	 Attraction deck onto the battlefield.)
//	 At the beginning of your end step, if you control three or more
//	 Attractions, you draw a card and you lose 1 life."
//
// An intervening "if" (CR 603.4): read as the end step begins and again as the
// ability resolves, counting the Attractions the controller controls through
// the layers (Smelt-Ward Gatekeepers' shape).
//
// No simplification.
func init() {
	const name = "Discourtesy Clerk"
	effects.Register(effects.Spec{
		OracleID:     "0aafaef7-4827-4c80-87db-060f5be803f9",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOpenAnAttraction(name),
			discourtesyClerkEndStep(name),
		},
	})
}

func discourtesyClerkEndStep(name string) game.TriggeredAbility {
	cond := effects.CondBoard{
		Name: "you control three or more Attractions",
		Test: func(ctx *effects.Context) bool {
			return effects.CountControlled(ctx.Game, ctx.Controller(), game.IsAttraction) >= 3
		},
	}
	t := effects.InterveningIf(cond, effects.AtYourEndStep(name+" — you draw a card and you lose 1 life",
		effects.Do(effects.DrawCards{N: 1}, effects.YouLoseLife(1))))
	base := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return base(ev, source, lki, g) && effects.CountControlled(g, source.Controller, game.IsAttraction) >= 3
	}
	return t
}
