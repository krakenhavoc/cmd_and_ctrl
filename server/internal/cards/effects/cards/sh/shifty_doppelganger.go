package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shifty Doppelganger — Creature — Shapeshifter {2}{U}, 1/1 (Odyssey, #5613):
//
//	"{3}{U}, Exile this creature: You may put a creature card from your hand onto
//	 the battlefield. If you do, that creature gains haste until end of turn. At
//	 the beginning of the next end step, sacrifice that creature. If you do,
//	 return this card to the battlefield."
//
// Sneak Attack's put-from-hand, with the Doppelganger exiled as a cost. The
// creature is put, never cast; the delayed trigger sacrifices it only if it is
// still that object under your control (CR 603.7c), and only when the sacrifice
// happened does the exiled Doppelganger come back, under its owner's control.
// Declining the put makes no delayed trigger, and the Doppelganger stays exiled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b9be00a5-448f-4c90-b9ca-b30bcdfe95f2",
		Name:         "Shifty Doppelganger",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{U}, Exile this creature: You may put a creature card from your hand onto the battlefield. If you do, that creature gains haste until end of turn. At the beginning of the next end step, sacrifice that creature. If you do, return this card to the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{3}{U}"), effects.ExileThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutFromHandOntoBattlefield{
					Match:    effects.Creature(),
					Optional: true,
					Label:    "Shifty Doppelganger — you may put a creature card from your hand onto the battlefield",
					ThenTail: effects.OldD021ShiftyEntered,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
