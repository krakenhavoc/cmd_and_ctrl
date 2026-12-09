package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Omnipresent Impostor — Basic Creature — Shapeshifter {2} 2/1 (Mystery
// Booster 2 playtest card, S82 GAP11 batch k013, seam S11-14):
//
//	"Changeling
//	 Omnipresent Impostor has all card names.
//	 As you search your library for one or more cards, you may choose
//	 Omnipresent Impostor as one of those cards. (For example, if you search
//	 for two land cards, you may find Omnipresent Impostor and a land card.)"
//
// Changeling is the printed keyword (CR 702.73a). "Has all card names" is a
// static ability of the permanent (CR 113.6: it says no zone, so it works on
// the battlefield): a layer 3 flag, Characteristic.AllCardNames (CR 612.7's
// shape, 201.2a), read by every name comparison through the readers in
// game/all_card_names.go. The search clause says where it works, its
// owner's own library (CR 113.6b): Spec.SearchAdmitsSelf, which every
// search of that library reads whatever quality it states.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fef7369d-ebd6-4616-8a37-1f57b12bf2c8",
		Name:         "Omnipresent Impostor",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Omnipresent Impostor has all card names.",
			Layer:     game.Layer3Text,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.AllCardNames = true
			},
		}},
		SearchAdmitsSelf: true,
	})
}
