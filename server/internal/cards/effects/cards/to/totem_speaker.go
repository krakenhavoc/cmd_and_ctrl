package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Totem Speaker — Creature — Elf Druid {4}{G}, 3/3 (Legions, #5609):
//
//	"Whenever a Beast enters, you may gain 3 life."
//
// Any player's Beast, token or card, triggers it; the "may" is asked as the
// ability resolves (CR 603.5). Berserk Murlodont's Beast type is a word of the
// Speaker's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61aa0e56-e8d9-4223-895f-e54cdc5a3f0f",
		Name:         "Totem Speaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, effects.OldD037AnyCreatureOfTypeEntered("Beast"),
				"Totem Speaker — you gain 3 life", effects.Do(effects.GainLife{Amount: 3})),
				"Totem Speaker — gain 3 life?"),
		},
	})
}
