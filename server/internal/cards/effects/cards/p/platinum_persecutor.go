package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Platinum Persecutor — Artifact Creature — Angel Demon {5}, 5/5 (Unknown
// Event, S82 gap7 f066, #6479):
//
//	"Flying
//	 Players can't lose the game or win the game.
//	 At the beginning of your upkeep, if each player has an empty library,
//	 sacrifice Platinum Persecutor and you win the game."
//
// A gate on every player in both directions (GateEachPlayer, ADR 0057
// Decision 4), read off the battlefield, so it lifts the moment the Persecutor
// leaves. The upkeep trigger has an intervening "if" (CR 603.4) checked as it
// triggers and again as it resolves; the sacrifice comes first, so the win is
// no longer gated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "125563c7-3e10-4786-94b5-9ceedddd3cbb",
		Name:            "Platinum Persecutor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		GameEndGates:    []game.GameEndGate{{Scope: game.GateEachPlayer, CantLose: true, CantWin: true}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && platinumPersecutorEmptyLibraries(g)
			}, "Platinum Persecutor — if each player has an empty library, sacrifice it and you win the game",
				func(g *game.Game, item *game.StackItem) error {
					if !platinumPersecutorEmptyLibraries(g) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					if err := effects.SacrificeThisIfStillOnBattlefield(g, item); err != nil {
						return err
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(ctx)
				}),
		},
	})
}

// platinumPersecutorEmptyLibraries is the intervening "if": every player still
// in the game has an empty library.
func platinumPersecutorEmptyLibraries(g *game.Game) bool {
	any := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		any = true
		if p.Library != nil && len(p.Library.Cards) > 0 {
			return false
		}
	}
	return any
}
