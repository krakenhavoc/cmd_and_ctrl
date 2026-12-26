package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chimil, the Inner Sun — Legendary Artifact {6}:
//
//	"Spells you control can't be countered.
//	 At the beginning of your end step, discover 5."
//
// The discover is ADR 0099's (game/discover.go). The first line is
// ADR 0106 §4's battlefield static (#1806): a statement the counter
// gate reads off the battlefield whenever something tries to counter a
// spell, so it covers every spell its controller controls while Chimil
// is out with its abilities — one cast before Chimil arrived, a copy,
// the spell discover casts — and none once Chimil has gone.
//
// The end-step row declares its discover for the bot (#8388): one
// discover 5 at each of its controller's end steps.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "119d9671-61ba-4629-89b1-f94bdec5cb74",
		Name:         "Chimil, the Inner Sun",
		Completeness: effects.CompletenessFull,
		Discovers:    true,
		SpellsCantBeCountered: []game.CounterShieldStatic{
			effects.SpellsYouControlCantBeCountered("Spells you control can't be countered."),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.AtYourEndStep("Chimil, the Inner Sun — discover 5", effects.DiscoverN(5)),
				game.Purpose{Fires: game.FiresYourEndStep, Discover: 5}),
		},
	})
}
