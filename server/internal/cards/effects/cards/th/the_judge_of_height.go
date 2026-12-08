package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Judge of Height — Legendary Creature — Giant Wizard {3}{R}{W}, 0/6
// (Unknown Event playtest, S9-21 #6479):
//
//	"Trample
//	 The Judge of Height gets +1/+0 for each creature on the battlefield
//	 that it's taller than. (A creature's height is equal to its toughness
//	 plus its mana value.)"
//
// The bonus is game.CardDef.PowerPerShorterCreature, a layer-7c effect
// applied after every other toughness change it depends on
// (game/height_power.go): each creature, any player's, whose toughness plus
// mana value is less than the Judge's counts once; an equal height does not.
// Trample is the printed keyword.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "f868bc09-60dd-4fe5-8de2-a604ea0ace93",
		Name:                    "The Judge of Height",
		Completeness:            effects.CompletenessFull,
		PrintedKeywords:         []string{"trample"},
		PowerPerShorterCreature: 1,
	})
}
