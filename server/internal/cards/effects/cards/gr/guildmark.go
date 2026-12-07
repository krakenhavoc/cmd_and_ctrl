package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Guildmark — Artifact {2} (unk):
//
//	"Pledge (Join a two-colored guild if you haven't already this game.)
//	 {T}: Add one mana of your guild's colors."
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): pledge happens as the permanent enters, once per player per
// game (PledgeAsEnters). The mana is one of the controller's guild's two
// colours, read as the ability is activated; with no guild it adds none.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "68936cc2-f063-4d7e-a319-d55659a22919",
		Name:            "Guildmark",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"You pledge as this enters the battlefield, and only if you haven't joined a guild yet this game."},
		AsEnters:        effects.PledgeAsEnters("Guildmark"),
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Label:        "Add one mana of your guild's colors",
			ProducedFunc: effects.ProducedGuildColors(1),
		}},
	})
}
