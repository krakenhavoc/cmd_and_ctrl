package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hermit Druid Avatar — Vanguard (MTGO Vanguard, hand -2, life -2):
//
//	"At the beginning of your upkeep, put a land card from your library
//	 chosen at random onto the battlefield."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). "A land card
// from your library chosen at random" is the seek pick (S7-03): a random
// land card of the library on the keyed pick stream, nothing when there
// is none, nothing searched or shuffled. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e09485a8-fbdc-4acf-a0c8-43963bd2819f",
		Name:         "Hermit Druid Avatar",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, LandsUntapped: 1},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hermit Druid Avatar — put a land card from your library chosen at random onto the battlefield",
				effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.IsLand() }, Dest: game.ZoneBattlefield})),
		},
	})
}
