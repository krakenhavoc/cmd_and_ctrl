package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Paradise Plume — Artifact {4} (Commander 2021, S82 older-set gap c006, #5504):
//
//	"As this artifact enters, choose a color.
//	 Whenever a player casts a spell of the chosen color, you may gain 1 life.
//	 {T}: Add one mana of the chosen color."
//
// Kraken's Eye's optional life gain with any player's cast of the chosen colour
// as the trigger (Jeweled Torque's watch), and Sol Grail's mana ability of the
// chosen colour. The colour is chosen as it enters and read off the permanent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "665e52f1-901b-49a1-bfbd-ee38bdee8983",
		Name:         "Paradise Plume",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForMana, "Paradise Plume"),
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventCast, effects.AnyPlayerCastsASpellOfTheChosenColor,
				"Paradise Plume — you may gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
				"Paradise Plume — gain 1 life?"),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			ProducedFunc: effects.ProducedChosenColor(),
			Label:        "Add one mana of the chosen color",
		}},
	})
}
