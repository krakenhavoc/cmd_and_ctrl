package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rhystic Cave — Land (Prophecy, S82 #5617):
//
//	"{T}: Choose a color. Add one mana of that color unless any player pays
//	 {1}. Activate only as an instant."
//
// A mana ability (CR 605.1a) whose resolution asks the table: the colour
// is chosen (named with the activation, or asked), then every player is
// offered {1} in APNAP order from the active player (CR 101.4, ADR 0150),
// and the mana is added only when everyone has declined
// (game.ManaAbilityShape.UnlessAnyPlayerPays, ADR 0150's amendment of
// 2026-11-30). "Activate only as an instant" is OnlyAsAnInstant: it can be
// activated only while its controller holds priority, never while a spell
// is being cast or a cost paid (its ruling), so the auto-tapper never uses
// it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "609fbc2c-514a-4feb-aaad-b9e6dcfd335c",
		Name:         "Rhystic Cave",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:                effects.ManaAbilityCost{Tap: true},
			Produced:            "{W|U|B|R|G}",
			Label:               "{T}: Choose a color. Add one mana of that color unless any player pays {1}. Activate only as an instant.",
			Condition:           effects.OnlyAsAnInstant(),
			UnlessAnyPlayerPays: "{1}",
		}},
	})
}
