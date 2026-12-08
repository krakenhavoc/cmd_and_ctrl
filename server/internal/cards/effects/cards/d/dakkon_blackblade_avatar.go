package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dakkon Blackblade Avatar — Vanguard (MTGO Avatars, GAP8 batch g041,
// #6479):
//
//	"You may play any colored card from your hand as a copy of a basic land
//	 card chosen at random that can produce mana of one of the card's
//	 colors."
//
// A cast-as permission (seam S8-25, game/cast_as.go) on the vanguard, which
// works from the command zone (CR 902.7): a colored card in its owner's
// hand may be played as a land, as a copy of a basic land card drawn at
// random on the keyed pick stream from the catalog's basic land cards
// (the owner's Q2 a; snow-covered basics included) that can produce mana of
// one of its colors. It is a land play (CR 305.1): the land window and a
// land drop are needed, and the land drop is spent. Anywhere but the
// battlefield it is its own card again (CR 400.7). The vanguard's hand and
// life modifiers are its printed ones. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "43e77b55-b1bf-414e-aee9-bbff7377c13e",
		Name:         "Dakkon Blackblade Avatar",
		Completeness: effects.CompletenessFull,
		CastAs: []game.CastAsPermission{{
			Label:    "Play as a random basic land",
			Text:     "You may play any colored card from your hand as a copy of a basic land card chosen at random that can produce mana of one of the card's colors.",
			Who:      game.CastAsYou,
			To:       game.CastAsRandomBasicLand,
			Colored:  true,
			FromHand: true,
		}},
	})
}
