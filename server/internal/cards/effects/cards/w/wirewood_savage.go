package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wirewood Savage — Creature — Elf {2}{G}, 2/2 (Onslaught, #5610):
//
//	"Whenever a Beast enters, you may draw a card."
//
// Any Beast entering under any player's control, the Savage's own controller
// drawing (Old790CreatureEnteredOfTypes' "any controller" watch; "Beast" is a
// word of the card's text and a changeling counts). The "you may" is asked as
// the trigger resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "45579312-499f-41de-b16e-a231d65a2053",
		Name:         "Wirewood Savage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(effects.On(game.EventETB, effects.Old790CreatureEnteredOfTypes("Beast"),
				"Wirewood Savage — draw a card", effects.Do(effects.DrawCards{N: 1})),
				"Wirewood Savage — draw a card?", 1),
		},
	})
}
