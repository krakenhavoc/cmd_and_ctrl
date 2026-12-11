package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pulse of the Hunter Maze — Instant {1}{G}{G} (Unknown Event, S82 gap7 f067,
// #6479):
//
//	"Target opponent gets a poison counter. Then, if you have more poison
//	 counters than that player, return Pulse of the Hunter Maze to its owner's
//	 hand."
//
// The counter is put by the caster; the comparison is made after it landed
// (the counter goes through the CR 614 window, so a replacement that changes it
// is respected), and the spell returns to its owner's hand as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe10bf1d-eead-49fc-9a00-ef938fa0da2a",
		Name:         "Pulse of the Hunter Maze",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				if err := ctx.Game.AddPlayerCounterByForEffect(item.Controller, t.ID, game.CounterPoison, 1); err != nil {
					return err
				}
				me, them := ctx.Game.PlayerByIDForEffect(item.Controller), ctx.Game.PlayerByIDForEffect(t.ID)
				if me != nil && them != nil && me.Counters[game.CounterPoison] > them.Counters[game.CounterPoison] {
					ctx.Game.ReturnResolvingSpellToHandForEffect(item.SourceCardID)
				}
			}
			return nil
		},
	})
}
