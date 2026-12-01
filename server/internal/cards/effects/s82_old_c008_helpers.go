package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// AuraAddsAnyCombinationWhenLandTapped is "Whenever enchanted land is tapped for
// mana, its controller adds an additional N mana in any combination of colors"
// (Dawn's Reflection, S82 older-set gap c008): Wild Growth's attached-land mana
// trigger with Market Festival's output, a triggered mana ability (CR 605.1b)
// that uses no stack.
func AuraAddsAnyCombinationWhenLandTapped(name string, n int) game.ManaTrigger {
	return WheneverAttachedTapsForMana(
		name+" — add an additional "+map[int]string{1: "one", 2: "two", 3: "three"}[n]+" mana in any combination of colors",
		AnyCombinationOfColors(n))
}
