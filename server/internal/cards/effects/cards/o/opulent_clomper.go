package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Opulent Clomper — Creature — Ouphe {1}{G}, */* (Alchemy: Edge of
// Eternities, S82 GAP7 f095, #6479):
//
//	"Vivid — Opulent Clomper's power and toughness are each equal to the
//	 number of colors among permanents you control.
//	 At the beginning of your upkeep, if this creature isn't all colors, it
//	 becomes a random color that it isn't in addition to its other colors."
//
// Vivid is a layer-7a characteristic-defining ability; the colors among
// permanents are Squawkroaster's count. The upkeep trigger has an
// intervening "if" (CR 603.4), checked as it triggers and as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "625fd230-475c-4caf-b2a1-6baf66846d97",
		Name:         "Opulent Clomper",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.OldF095ClomperVivid()},
		Triggered:    []game.TriggeredAbility{effects.OldF095ClomperUpkeep()},
	})
}
