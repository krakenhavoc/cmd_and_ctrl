package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Limitless Rekindling — {3}{R}{R} Kindred Sorcery — Elemental (Alchemy:
// Lorwyn Eclipsed, GAP8 batch g012, #6479):
//
//	"Conjure a random instant or sorcery card from the Lorwyn Eclipsed
//	 expansion into exile. Until end of turn, you may cast that card without
//	 paying its mana cost.
//	 Storm"
//
// One catalog instant or sorcery card printed in Lorwyn Eclipsed (set code
// ecl; a reprint in it counts, CatalogCardFilter.InSet) is drawn on the keyed
// pick stream (the owner's Q2 a makes the C2 catalog the pool), conjured face
// up into exile, and offered for a cast without paying its mana cost until
// end of turn, at its normal timing. Storm copies the spell for each spell
// cast before it this turn (CR 702.40), and each copy conjures its own card.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "85923c82-16c8-4291-b7c0-b8a4b9355804",
		Name:         "Limitless Rekindling",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Storm()},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ConjureRandomCatalogCardIntoExileCastFree(ctx,
				game.CatalogCardFilter{AnyCardType: []string{"instant", "sorcery"}, InSet: "ecl"},
				"Limitless Rekindling", "Limitless Rekindling — until end of turn, you may cast that card without paying its mana cost")
		},
	})
}
