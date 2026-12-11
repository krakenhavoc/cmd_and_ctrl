package cardshu

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Irrefutable Evidence — Instant {1}{U} (Unknown Event playtest, S82
// S9-20, #6479):
//
//	"Treat Irrefutable Evidence's mana value as 10 while it's in your
//	 graveyard.
//	 Draw a card.
//	 When you collect Irrefutable Evidence as evidence, draw a card."
//
// The first line is Spec.GraveyardManaValue: every mana value read of the
// card in a graveyard sees 10, so it alone collects evidence 10 or less
// (CR 701.59a) and is too big for a "mana value N or less" graveyard
// predicate; anywhere else it is 2. The last line triggers from exile, where
// the collection puts it (TriggeredAbility.Zones): the EventCollectEvidence
// its owner's collection announces names it among the exiled cards. Its owner
// controls the trigger (CR 113.6, 108.4).
//
// No simplification.
func init() {
	collected := effects.On(game.EventCollectEvidence, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return source != nil && ev.Actor == source.Owner && slices.Contains(ev.CardIDs, source.InstanceID)
	}, "Irrefutable Evidence — when you collect it as evidence, draw a card", effects.Do(effects.DrawCards{N: 1}))
	collected.Zones = []game.ZoneKind{game.ZoneExile}
	effects.Register(effects.Spec{
		OracleID:           "707b30b9-e831-4c3c-b1e9-727ac1955539",
		Name:               "Irrefutable Evidence",
		Completeness:       effects.CompletenessFull,
		Purpose:            game.Purpose{Draws: 1, Answers: game.AnswerValue},
		GraveyardManaValue: 10,
		OnResolve:          effects.ResolveSteps(effects.DrawCards{N: 1}),
		Triggered:          []game.TriggeredAbility{collected},
	})
}
