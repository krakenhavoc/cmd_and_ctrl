package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Val, Marooned Surveyor — Legendary Creature — Human Scout {2}{R}{G/W} 3/3
// (Alchemy: Edge of Eternities, S82 GAP8 g050, seam S8-30, #6479):
//
//	"Vigilance
//	 Whenever you discover, investigate, scry, surveil, or seek one or more
//	 cards, Val deals 2 damage to each opponent and you gain 2 life."
//
// One printed ability with five trigger conditions, so one trigger watching
// five kinds (OnAny): EventDiscover (CR 701.57b), EventInvestigate
// (CR 701.16a), EventScry (CR 701.22) and EventSurveil (CR 701.25), each
// emitted once per completed action by its actor, and game.EventSeek
// (seek_event.go), once per seek that found a card. A scry or surveil of an
// empty library emits nothing, so it looked at no cards and Val does not
// trigger. Each action is its own trigger: scrying and then surveilling is
// two.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a9ddb7b1-98cc-4fbd-b8e2-09c5267d59a6",
		Name:            "Val, Marooned Surveyor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventDiscover, game.EventInvestigate, game.EventScry, game.EventSurveil, game.EventSeek},
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && ev.Actor == source.Controller
				},
				"Val, Marooned Surveyor — 2 damage to each opponent and you gain 2 life",
				effects.Do(effects.DamageEachOpponent{N: 2}, effects.GainLife{Amount: 2})),
		},
	})
}
