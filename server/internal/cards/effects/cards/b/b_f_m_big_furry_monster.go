package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// B.F.M. (Big Furry Monster) — the left half (Unglued #28), Creature — The
// Biggest, Baddest, Nastiest, with no mana cost and no power or
// toughness; the right half (#29) has {B}x15 and 99/99. Across both:
//
//	"You must cast both B.F.M. cards to put B.F.M. onto the battlefield.
//	 If one B.F.M. card leaves the battlefield, sacrifice the other.
//	 B.F.M. can't be blocked except by three or more creatures."
//
// S82 S11-15 (#6479), built on the owner's Q30 (a) reading
// (docs/rulings/un-readings.md, "Q30"): B.F.M. is one permanent made of
// two cards. With both in hand, casting the right half (the one with the
// mana cost; the left has none, CR 118.6) casts both as one spell for
// {B}x15, the left half combined into it from the hand
// (game/two_card_spell.go, on S8-18's combined object): one 99/99 black
// creature with both cards' text, named B.F.M. (Big Furry Monster).
// Countered, or leaving the battlefield, it separates into both cards in
// the same zone, so "sacrifice the other" never finds a lone half; a lone
// half can never enter the battlefield at all. The blocking clause is the
// three-blocker minimum (Pathrazer of Ulamog), printed across both
// halves and declared once, on this one.
//
// The reading is this card's caveat, flagged CaveatIsReading.
func init() {
	effects.Register(effects.Spec{
		OracleID:              bfmLeft,
		Name:                  "B.F.M. (Big Furry Monster)",
		Completeness:          effects.CompletenessFull,
		Caveats:               []string{bfmReading},
		CaveatIsReading:       true,
		CastsTogetherWith:     bfmRight,
		CastsTogetherTypeLine: bfmTypeLine,
		BlockRules:            []game.BlockRule{effects.MinBlockers(effects.OnSelf(), 3)},
	})
}

// The two halves' oracle IDs, and the type line they print together.
const (
	bfmLeft     = "8fd7503b-e722-49a7-a8ac-786e7354bc95"
	bfmRight    = "d0bd00f2-91bb-4c9c-a8e7-f8aeadc0bbb9"
	bfmTypeLine = "Creature — The Biggest, Baddest, Nastiest, Scariest Creature You'll Ever See"
)

// bfmReading is the owner's Q30 reading, as each half's caveat.
const bfmReading = "Read as one 99/99 creature made of both B.F.M. cards: with both in your hand you cast them together as one spell for both mana costs, and both cards always go to the same zone, so neither is ever on the battlefield alone."
