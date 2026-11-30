package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Demonic Attorney — Sorcery {1}{B}{B} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Remove this card from your deck before playing if you're not playing for
//	 ante.
//	 Each player antes the top card of their library."
//
// An ante card, built with its ante text inert (#5724, CR 407; the Ante cards
// section of docs/adding-cards.md): C2 never plays for ante, so anteing does
// nothing and the spell resolves having done nothing (CR 609.3). The deck
// sentence is deck legality, not an ability.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "65a9f643-063f-406a-8d5a-5ebbe0f04c3d",
		Name:         "Demonic Attorney",
		Completeness: effects.CompletenessFull,
	})
}
