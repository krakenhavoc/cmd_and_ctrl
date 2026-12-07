package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Five-Finger Discount — Sorcery {4}{U}{U} (Unstable, S82 seam S8-09,
// #6479):
//
//	"Put target nonland permanent into your hand. You may spend mana as
//	 though it were mana of any color the next time you cast that card."
//
// "Into your hand" puts the permanent into its owner's hand (CR 400.3), a
// bounce. When you own it, the card gains a hand permission that only
// widens payment: any mana may pay its coloured symbols the next time you
// cast it, at its own timing and for any cost it offers (CR 609.4b). The
// permission names that object, so casting it (or the card leaving the
// hand any other way) ends it (CR 400.7). A card that went to another
// player's hand is one you never cast from there, so it gains nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bbcf8390-b712-4c58-94a3-01acf4663752",
		Name:         "Five-Finger Discount",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OnResolve:    effects.BounceTargetToYourHandThenSpendAnyColorNextCast,
	})
}
