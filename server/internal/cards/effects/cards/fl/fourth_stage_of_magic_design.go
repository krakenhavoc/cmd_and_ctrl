package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fourth Stage of Magic Design — {5}{U}{U} Enchantment (Unknown Event,
// GAP8 batch g041, #6479):
//
//	"Once per turn, you may cast a nonland card as though it was another
//	 card of your choice with the same mana cost. You can't choose the same
//	 card twice. (Mana cost includes color. No looking cards up!)"
//
// A cast-as permission (seam S8-25, game/cast_as.go): a nonland card in
// its controller's hand may be declared as another nonland catalog card
// (the owner's Q2 a) of their choice with an identical mana cost (CR 202.1)
// and cast as it, once each turn for this object; a card chosen is never
// offered again while it is this object. "No looking cards up!" is advice
// to a paper player: the choice is from the catalog's names. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1b62005b-648e-4407-856a-525c19042706",
		Name:         "Fourth Stage of Magic Design",
		Completeness: effects.CompletenessFull,
		CastAs: []game.CastAsPermission{{
			Label:       "Cast as another card with the same mana cost",
			Text:        "Once per turn, you may cast a nonland card as though it was another card of your choice with the same mana cost. You can't choose the same card twice.",
			Who:         game.CastAsYou,
			To:          game.CastAsSameManaCost,
			NonLand:     true,
			OncePerTurn: true,
			NotTwice:    true,
		}},
	})
}
