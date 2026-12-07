package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tasteful Offering — Sorcery {1}{B} (Alchemy: Bloomburrow, S82 GAP8 g049,
// seam S8-30, #6479):
//
//	"You get a two-time boon with "Whenever you sacrifice one or more
//	 permanents, seek a nonland card." Create a Food token."
//
// A two-time boon is EmblemSpec.BoonTimes 2 (ADR 0099 amendment
// 2026-11-24): its one trigger triggers twice and the boon is gone after the
// second. "One or more" is one trigger per batch of sacrifices (CR 603.2c):
// sacrificing two permanents to one cost is one trigger and spends one use.
// The seek is seek.go's (seam S7-03).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd267d98-bb85-47e2-a7e8-3e6658ceb183",
		Name:         "Tasteful Offering",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		OnResolve:    effects.ResolveSteps(effects.CreateEmblem{}, effects.CreateToken{Template: effects.FoodToken(), N: 1}),
		Emblem: &effects.EmblemSpec{
			Label:     "Tasteful Offering boon",
			Text:      "Whenever you sacrifice one or more permanents, seek a nonland card.",
			Boon:      true,
			BoonTimes: 2,
			Triggered: []game.TriggeredAbility{
				effects.OncePerBatch(effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && ev.Actor == source.Controller
				}, "Tasteful Offering boon — seek a nonland card", effects.Do(effects.Seek{N: 1, Match: effects.SeekNonland}))),
			},
		},
	})
}
