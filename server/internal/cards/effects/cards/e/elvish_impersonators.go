package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Impersonators — Creature — Elves {3}{G}, */* (Unhinged, S82 GAP8
// g015, #6479):
//
//	"As this creature enters, roll a six-sided die twice. Its base power
//	 becomes the first result and its base toughness becomes the second
//	 result."
//
// S8-05's entry roll (game/entry_roll.go): two d6 rolled inside the entry
// window however it enters, the first kept result its base power and the
// second its base toughness (CR 613.4b), set as it arrives, so a +1/+1
// counter or a later set effect lands on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ed416b99-681a-4c83-8c4c-335766766d16",
		Name:         "Elvish Impersonators",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersRolling("As this creature enters, roll a six-sided die twice. Its base power and toughness become the results.",
				game.EntryRoll{Sides: 6, N: 2, BasePT: true}),
		},
	})
}
