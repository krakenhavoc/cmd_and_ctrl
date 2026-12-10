package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Bookie — {R} Creature — Goblin 1/1 (Unglued, S82 seam S10-07,
// #6479, gap10 batch j008):
//
//	"{R}, {T}: Reflip any coin or reroll any die. (Activate only any time
//	 it makes sense.)"
//
// "Any time it makes sense" is the moment a coin or a die has landed and
// before its result is final: the dice modify window for a die
// (game/dice_modifiers.go, CR 706.2b) and the coin door's reflip window for
// a coin (game/coin_flip_door.go), on any player's roll or flip. One {R} and
// the {T} symbol (so not while summoning-sick, CR 302.6) pay for one die or
// one coin, and never while its abilities can't be activated (CR 602.5). A
// reflip is a flip, so Krark's Thumb doubles it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5160e929-48ea-4620-be54-20ea7b6fc964",
		Name:         "Goblin Bookie",
		Completeness: effects.CompletenessFull,
		DiceModifiers: []game.DiceModifier{
			{Label: "Goblin Bookie", Reroll: true, AnyPlayer: true, Mana: "{R}", TapSymbol: true, Activated: true},
			{Label: "Goblin Bookie", ReflipCoin: true, AnyPlayer: true, Mana: "{R}", TapSymbol: true, Activated: true},
		},
	})
}
