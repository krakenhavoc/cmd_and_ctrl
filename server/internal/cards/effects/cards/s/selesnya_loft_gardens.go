package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Selesnya Loft Gardens — Plane — Ravnica (March of the Machine Commander,
// S82 gap7 f003, #6479):
//
//	"If an effect would create one or more tokens, it creates twice that
//	 many of those tokens instead.
//	 If an effect would put one or more counters on a permanent, it puts
//	 twice that many of those counters on that permanent instead.
//	 Whenever chaos ensues, until end of turn, whenever you tap a land for
//	 mana, add one mana of any type that land produced."
//
// A plane (ADR 0216 §6): its abilities function only while it is face up
// in the command zone (CR 901.7), controlled by the planar controller
// (CR 901.6). The first two are Primal Vigor's token replacement and
// Doubling Season's counter replacement (CR 614.1a) for every player and
// every permanent; a cost's counters are not put by an effect. The chaos
// ability (CR 311.7) sets up a triggered mana ability for the turn
// (CR 605.1b) that outlives the plane: planeswalking away does not end it.
// "You" is the player who controlled the chaos ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0a4bf88d-106a-413b-9d80-8775c1ff5ded",
		Name:         "Selesnya Loft Gardens",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.AnyPlayersTokensDoubled("Selesnya Loft Gardens: double tokens"),
			effects.F003CountersFromEffectsDoubled("Selesnya Loft Gardens: double counters"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Selesnya Loft Gardens — until end of turn, whenever you tap a land for mana, add one mana of any type that land produced",
				effects.F003UntilEndOfTurnYourLandsAddOneManaOfAnyTypeProduced("Selesnya Loft Gardens — add one mana of any type that land produced")),
		},
	})
}
