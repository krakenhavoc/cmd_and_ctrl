package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Enroll in the Coalition — Enchantment {3}{W} (Mystery Booster 2 playtest, S82
// gap7 f038, #6479):
//
//	"You are a Flagbearer.
//	 While choosing targets as part of casting a spell or activating an
//	 ability, your opponents must choose at least one Flagbearer if able."
//
// The Flagbearer seam (#6236) with a player as the Flagbearer: the first ability is
// a layer-6 self static the engine reads as "its controller is a Flagbearer"
// (Characteristic.FlagbearerPlayer, F038YouAreAFlagbearer), the second is the
// Flagbearer target rule (CR 601.2c). The engine judges an opponent's whole
// announcement: when any target step could have chosen a Flagbearer creature on
// the battlefield or this player and none is chosen, it is refused. The text names
// no battlefield, so the player counts. A triggered ability's targets are not
// "casting a spell or activating an ability" and are not bound.
//
// No simplification.
func init() {
	rule := effects.FlagbearerTargetRule()
	rule.Label = "While choosing targets as part of casting a spell or activating an ability, your opponents must choose at least one Flagbearer if able."
	effects.Register(effects.Spec{
		OracleID:     "83534e50-0147-4ecc-a703-25ef1dfe4be6",
		Name:         "Enroll in the Coalition",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.F038YouAreAFlagbearer(), rule},
	})
}
