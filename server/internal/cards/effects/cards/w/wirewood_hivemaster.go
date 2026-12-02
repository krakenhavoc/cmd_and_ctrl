package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wirewood Hivemaster — Creature — Elf {1}{G}, 1/1 (Legions, #5609):
//
//	"Whenever another nontoken Elf enters, you may create a 1/1 green Insect
//	 creature token."
//
// Miirym's nontoken-type watch without "you control": any player's Elf card
// other than the Hivemaster triggers it, and the Hivemaster's controller makes
// the token. The "may" is asked as the ability resolves (CR 603.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "20339b68-b617-45a6-b569-cc6231641e88",
		Name:         "Wirewood Hivemaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, effects.OldD038AnotherNontokenCreatureOfTypeEntered("Elf"),
				"Wirewood Hivemaster — create a 1/1 green Insect creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: 1})),
				"Wirewood Hivemaster — create a 1/1 green Insect creature token?"),
		},
	})
}
