package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gardenize — Enchantment {1}{G}{G} (Reality Fracture):
//
//	"Whenever a creature you control dies, put a charge counter on this
//	 enchantment.
//	 At the beginning of your first main phase, add {G} for each charge
//	 counter on this enchantment."
//
// "First main phase" is the precombat main (EventBeginPrecombatMain,
// which the engine emits for the active player once per turn). The mana
// is added as the trigger resolves and empties at the end of the phase,
// as the rules say (CR 106.4). The counter count is read at resolution,
// so a creature that dies in response still counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e74a2a4c-ca3c-49e8-9b0f-b4d1bb91fb54",
		Name:         "Gardenize",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.WheneverACreatureYouControlDies("Gardenize — put a charge counter on this enchantment", func(g *game.Game, item *game.StackItem) error {
				return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterCharge, N: 1}.Apply(effects.NewContext(g, item))
			})),
			effects.AtYourPrecombatMain("Gardenize — add {G} for each charge counter on this enchantment", func(g *game.Game, item *game.StackItem) error {
				n := effects.ChargeCountersOn(g, item.Controller, item.SourceCardID)
				if n <= 0 {
					return nil
				}
				return effects.AddMana{Player: item.Controller, Amount: effects.ManaN(n, "G")}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
