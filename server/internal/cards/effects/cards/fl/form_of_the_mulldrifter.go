package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Form of the Mulldrifter — {4}{U} Tribal Enchantment — Elemental (Mystery
// Booster 2 playtest, GAP8 batch g041, #6479):
//
//	"When Form of the Mulldrifter enters, draw two cards.
//	 You may cast creature cards from your hand as though they were the card
//	 Mulldrifter. (You can still evoke this way. They're Mulldrifters.)"
//
// The enters trigger draws two. The second ability is a cast-as permission
// (seam S8-25, game/cast_as.go): a creature card in its controller's hand
// may be declared as the catalog's Mulldrifter and cast as it, so the spell
// and the permanent it becomes are Mulldrifters (CR 707.13's Oracle
// reference is the C2 catalog, the owner's Q2 a) — its mana cost, flying,
// its enters trigger and its evoke {2}{U}, which Mulldrifter's own catalog
// row offers as an alternative cost (CR 702.74a). Anywhere else the card is
// its own card (CR 400.7). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ffbaefad-4207-4d5e-bf35-d6e2ab079617",
		Name:         "Form of the Mulldrifter",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Form of the Mulldrifter — draw two cards", effects.Do(effects.DrawCards{N: 2})),
		},
		CastAs: []game.CastAsPermission{{
			Label:    "Cast as Mulldrifter",
			Text:     "You may cast creature cards from your hand as though they were the card Mulldrifter.",
			Who:      game.CastAsYou,
			To:       game.CastAsNamedCard,
			Card:     "24d0f5e7-0d9e-4b76-900e-a7274e80312d", // Mulldrifter
			CardType: "creature",
			FromHand: true,
		}},
	})
}
