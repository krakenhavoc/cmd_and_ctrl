package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stika, Playtestress — Legendary Creature — Human Druid {2}{W}, 2/3 (Unknown
// Event, S82 gap7 f165, #6479):
//
//	"Whenever you cast a playtest card, draw a card. This ability triggers only
//	 once each turn."
//
// A playtest card is a fact of the card's printing (game.PrintedFacts, S7-10).
// The once-per-turn limit is counted when the ability triggers, so a trigger that
// is then countered still used the turn up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad6b90c4-739c-49ab-9735-20dd4b7b9338",
		Name:         "Stika, Playtestress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggersOnlyOnceEachTurn(effects.WheneverYouCast(effects.PlaytestPrinting(), "Stika, Playtestress — draw a card", effects.Do(effects.DrawCards{N: 1}))),
		},
	})
}
