package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Etched Oracle Avatar — Vanguard (MTGO Vanguard, hand +1, life -4):
//
//	"You may pay {W}{U}{B}{R}{G} rather than pay the mana cost for spells
//	 that you cast."
//
// Fist of Suns' granted alternative cost (CR 118.9), which the cast
// enumerator also reads off a command-zone source (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "731113a2-1366-41a4-9a34-61400ab3aa92",
		Name:                    "Etched Oracle Avatar",
		Completeness:            effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.PayWUBRGForSpellsYouCast()},
	})
}
