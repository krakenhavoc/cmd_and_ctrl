package cardslu

import (
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// May of the Machine — Sorcery {2}{B} (Unknown Event, S82 gap7 batch f267, #6479):
//
//	"Destroy target creature or planeswalker.
//	 If today's date is May 6th, scry 1. If today's date is May 7th, fateseal 1. (To fateseal 1, look
//	 at the top card of an opponent's library. You may put that card on the bottom of their library.)"
//
// Today's date is the server's (Q11 (a), game/calendar_clock.go: UTC), read as the spell resolves.
// The destroy is checked on its own (CR 608.2b); the date clauses apply whether or not anything was
// destroyed. Fateseal is Karona, False God's: you choose the opponent, look at their top card and may
// put it on the bottom.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8954a62c-3d58-4cca-89a5-e8dd3f859743",
		Name:         "May of the Machine",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 1}, // only on May 6th; the rider is declared as printed
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) > 0 && item.Targets[0].Kind == game.TargetCard && ctx.IsTargetLegal(item.Targets[0]) {
				if err := (effects.DestroyTarget{Target: item.Targets[0].ID}).Apply(ctx); err != nil {
					return err
				}
			}
			now := ctx.Game.CalendarNowForEffect()
			if now.Month() != time.May {
				return nil
			}
			switch now.Day() {
			case 6:
				return effects.Scry{Player: ctx.Controller(), N: 1}.Apply(ctx)
			case 7:
				return effects.OldC002Fateseal1(ctx.Game, item)
			}
			return nil
		},
	})
}
