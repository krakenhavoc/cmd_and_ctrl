package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Colossal Dreadmaw — {4}{G}{G} Legendary Creature — Dinosaur 6/6
// (Mystery Booster 2 playtest, GAP9 batch h020, seam S9-11, #6479):
//
//	"Trample
//	 You may cast creature cards from your hand as though they were the card
//	 Colossal Dreadmaw. (They become Colossal Dreadmaws.)"
//
// Trample is printed. The second ability is a cast-as permission (seam
// S8-25, game/cast_as.go), as Form of the Mulldrifter's: a creature card in
// its controller's hand may be declared as the catalog's Colossal Dreadmaw
// and cast as it, so the spell and the permanent it becomes are Colossal
// Dreadmaws (CR 707.13's Oracle reference is the C2 catalog, the owner's
// Q2 a): {4}{G}{G}, a 6/6 Dinosaur with trample. Anywhere else the card is
// its own card (CR 400.7). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "549443ab-620e-433a-b782-386cb23b0052",
		Name:            "The Colossal Dreadmaw",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		CastAs: []game.CastAsPermission{{
			Label:    "Cast as Colossal Dreadmaw",
			Text:     "You may cast creature cards from your hand as though they were the card Colossal Dreadmaw.",
			Who:      game.CastAsYou,
			To:       game.CastAsNamedCard,
			Card:     "08c7db90-c0cf-4482-b7ee-bb033e5996d2", // Colossal Dreadmaw
			CardType: "creature",
			FromHand: true,
		}},
	})
}
