package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tibalt the Chaotic — Legendary Planeswalker — Tibalt {1}{R}{R}, loyalty 4
// (Commander Legends: Battle for Baldur's Gate playtest cards, cmb2; #6479):
//
//	"+1: Cast a copy of one of the following cards chosen at random—Ignorant Bliss, Crack the Earth, Blazing Volley.
//	 −3: Cast a copy of one of the following cards chosen at random—Seething Song, Dance with Devils, Flamebreak.
//	 −6: Cast a copy of one of the following cards chosen at random—Hellion Eruption, Insurrection, Warp World."
//
// The name is drawn from the keyed pick stream, the copy is made outside the
// game from the card database and cast during the ability's resolution for
// its own mana cost (CR 608.2g), and the controller must cast it if able
// (game.CastNamedCopyFromCollectionNowForEffect). A copy that cannot be cast
// (no legal target, not enough mana) ceases to exist. All nine are catalog
// cards.
//
// No simplification.
func init() {
	const name = "Tibalt the Chaotic"
	effects.Register(effects.Spec{
		OracleID:        "f8e4f19a-c224-4e42-b80b-69fa12d46c12",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Cast a copy of one of the following cards chosen at random—Ignorant Bliss, Crack the Earth, Blazing Volley.",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.CastACopyOfOneOfAtRandom(name, "Ignorant Bliss", "Crack the Earth", "Blazing Volley"),
			},
			{
				Label:  "−3: Cast a copy of one of the following cards chosen at random—Seething Song, Dance with Devils, Flamebreak.",
				Cost:   effects.LoyaltyCost(-3),
				Effect: effects.CastACopyOfOneOfAtRandom(name, "Seething Song", "Dance with Devils", "Flamebreak"),
			},
			{
				Label:  "−6: Cast a copy of one of the following cards chosen at random—Hellion Eruption, Insurrection, Warp World.",
				Cost:   effects.LoyaltyCost(-6),
				Effect: effects.CastACopyOfOneOfAtRandom(name, "Hellion Eruption", "Insurrection", "Warp World"),
			},
		},
	})
}
