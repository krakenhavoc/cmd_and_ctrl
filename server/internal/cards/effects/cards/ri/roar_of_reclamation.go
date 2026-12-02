package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Roar of Reclamation — Sorcery {5}{W}{W} (Fifth Dawn, #5604):
//
//	"Each player returns all artifact cards from their graveyard to the
//	 battlefield."
//
// Every player's artifact cards enter at once under their owner's control
// (the player returning them), as one event (CR 603.6a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a4372c4c-3577-43ca-a801-1f2bd1488a2f",
		Name:         "Roar of Reclamation",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var entries []game.BatchEntry
			for _, seat := range ctx.Game.Seats {
				if seat == nil || seat.Eliminated || seat.Graveyard == nil {
					continue
				}
				for _, c := range seat.Graveyard.Cards {
					if c.HasCardType("artifact") && !c.IsToken() {
						entries = append(entries, game.BatchEntry{CardID: c.InstanceID, From: game.ZoneGraveyard})
					}
				}
			}
			if len(entries) == 0 {
				return nil
			}
			return ctx.Game.PutOntoBattlefieldTogetherKeyedForEffect(entries, game.ZoneEntryOptions{}, game.KeyedTail{})
		},
	})
}
