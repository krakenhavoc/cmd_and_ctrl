package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Guilded Lotus — Artifact {5} (unk):
//
//	"Pledge (Join a two-colored guild if you haven't already this game.)
//	 {T}: Add three mana in any combination of your guild's colors"
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): pledge happens as the permanent enters, once per player per
// game (PledgeAsEnters). Each of the three mana is one of the
// controller's guild's two colours, read as the ability is activated;
// with no guild it adds none.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7ee002da-e8ee-4245-a6b8-9b9ada194cd2",
		Name:            "Guilded Lotus",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"You pledge as this enters the battlefield, and only if you haven't joined a guild yet this game."},
		AsEnters:        effects.PledgeAsEnters("Guilded Lotus"),
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Label:        "Add three mana in any combination of your guild's colors",
			ProducedFunc: effects.ProducedGuildColors(3),
		}},
	})
}
