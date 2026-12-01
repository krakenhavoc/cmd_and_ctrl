package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darkpact — Sorcery {B}{B}{B} (Limited Edition Alpha, S82 seam
// ante-target-card, #5642):
//
//	"Remove this card from your deck before playing if you're not playing for ante.
//	 You own target card in the ante. Exchange that card with the top card of your library."
//
// The deck-building line is ante text and is inert (#5724, see
// docs/adding-cards.md "Ante cards"). "Target card in the ante" is
// TargetCardInTheAnte: C2 never plays for ante, so there is never a card
// in the ante, the spell has no legal target and it can't be cast (CR
// 601.2c, 601.2e). The resolution body is therefore never reached; if it
// were, its only target would be gone and the spell would do nothing (CR
// 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74f10b9a-a286-49b2-bfa1-a427ff041bd4",
		Name:         "Darkpact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCardInTheAnte(),
		OnResolve:    func(*game.StackItem, *effects.Context) error { return nil },
	})
}
