package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Captain Eberhart — Legendary Creature — Human Soldier {1}{W}, 1/2
// (Alchemy: Edge of Eternities, S82 GAP7 f096, #6479):
//
//	"Double strike
//	 Spells cast from among cards you drew this turn cost {1} less to cast.
//	 Spells cast from among cards your opponents drew this turn cost {1} more
//	 to cast."
//
// Two cost modifiers of the Captain (CR 601.2f) keyed on the turn's record of
// which cards each player drew (Game.DrawnThisTurn): the discount applies to
// the Captain's controller casting a card they drew this turn, the tax to any
// other player casting a card they drew this turn. A card that left the hand
// and came back is a new object and drawn by no one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "89c85ad7-896d-44e6-a274-749a0be33ea7",
		Name:            "Captain Eberhart",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		CostModifiers:   effects.OldF096EberhartCostModifiers(),
	})
}
