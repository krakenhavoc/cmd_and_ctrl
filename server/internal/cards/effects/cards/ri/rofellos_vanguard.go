package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rofellos — Vanguard (Vanguard, hand -2, life +4):
//
//	"Whenever a creature you control dies, draw a card."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232). Zulaport Cutthroat's dies watcher: "you control" looks back to the creature as it died (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4856455-f979-4b08-afff-1c421d803211",
		Name:         "Rofellos",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, effects.ACreatureYouControlDied,
				"Rofellos — draw a card", effects.Do(effects.DrawCards{N: 1}))),
		},
	})
}
