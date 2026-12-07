package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Richard Garfield, Ph.D. — {3}{U}{U} Legendary Creature — Human Designer
// 2/2 (Unstable, GAP8 batch g041, #6479):
//
//	"You may play cards as though they were other cards of your choice with
//	 the same mana cost. You can't choose the same card twice. (Mana cost
//	 includes color.)"
//
// A cast-as permission (seam S8-25, game/cast_as.go): a card in its
// controller's hand may be declared as another catalog card (the owner's
// Q2 a) of their choice whose mana cost is identical, symbol for symbol
// (CR 202.1), and then cast or played as it. "Play" reaches lands: a land
// card has no mana cost (CR 202.1b), so it may be played as another card
// with none (another land), and a card with no mana cost may be played as a
// land; one cast as a card with no mana cost cannot be cast (CR 118.6). A
// card chosen is remembered on this Richard Garfield object and is not
// offered again while it is that object (CR 400.7 starts a new memory).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f2a71b45-85dd-448c-9dc0-6564b3411adf",
		Name:         "Richard Garfield, Ph.D.",
		Completeness: effects.CompletenessFull,
		CastAs: []game.CastAsPermission{{
			Label:    "Play as another card with the same mana cost",
			Text:     "You may play cards as though they were other cards of your choice with the same mana cost. You can't choose the same card twice.",
			Who:      game.CastAsYou,
			To:       game.CastAsSameManaCost,
			Lands:    true,
			NotTwice: true,
		}},
	})
}
