package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cabal Surgeon — Creature — Human Minion {2}{B}{B}, 2/1 (Torment, S82 gap
// d001, #5612):
//
//	"{2}{B}{B}, {T}, Exile two cards from your graveyard: Return target creature
//	 card from your graveyard to your hand."
//
// Bearscape's cost of two cards from the activator's graveyard (named at
// announce, CR 602.2b) with Corpse Hauler's return.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5528d0f1-4774-419f-ba1e-b2abdbce8735",
		Name:         "Cabal Surgeon",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}{B}, {T}, Exile two cards from your graveyard: Return target creature card from your graveyard to your hand.",
			Cost:    effects.Plus(effects.ManaCost("{2}{B}{B}"), effects.TapCost(), effects.ExileFromGraveyard(2, "two cards", nil)),
			Targets: effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn()),
			Effect:  effects.ReturnFirstLegalGraveyardTargetToHand,
		}},
	})
}
