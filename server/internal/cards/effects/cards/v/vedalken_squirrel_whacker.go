package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vedalken Squirrel-Whacker — Creature — Vedalken Guest {3}{U}, */*
// (Unfinity, S82 GAP9 h010, seam S9-03, #6479):
//
//	"As this creature enters, roll a six-sided die twice. Its base power
//	 becomes the first result and its base toughness becomes the second
//	 result.
//	 If you would roll one or more six-sided dice, instead roll them and you
//	 may exchange one result with this creature's base power or base
//	 toughness."
//
// The entry is S8-05's entry roll (game/entry_roll.go), as Elvish
// Impersonators': two d6 rolled inside the entry window however it enters,
// the first kept result its base power and the second its base toughness
// (CR 613.4b). The replacement is S9-03's exchange (game/dice_exchange.go,
// game.DiceModifier.Exchange): after its controller rolls d6 and before any
// modifier (CR 614.1a, 706.2b), they may exchange one die's natural result
// with this creature's base power or base toughness after layer 7b; the
// die shows the old number, and a new layer-7b effect with its own
// timestamp sets the base power or toughness to the die's (CR 613.7). Its
// own entry roll is made before it is on the battlefield, so it is not
// replaced by it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af1779f8-790e-4606-a02d-9eb4589d58cf",
		Name:         "Vedalken Squirrel-Whacker",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersRolling("As this creature enters, roll a six-sided die twice. Its base power and toughness become the results.",
				game.EntryRoll{Sides: 6, N: 2, BasePT: true}),
		},
		DiceModifiers: []game.DiceModifier{{Label: "Vedalken Squirrel-Whacker", Exchange: true, Sides: 6}},
	})
}
