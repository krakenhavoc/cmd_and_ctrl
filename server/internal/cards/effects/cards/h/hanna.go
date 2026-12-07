package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hanna — Vanguard (Vanguard series, hand +1, life -5):
//
//	"Spells you cast cost {1} less to cast."
//
// A cost modifier of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232): Because I Have Willed It's reduction for every spell its
// owner casts, generic mana only (CR 601.2f), so a spell with no generic mana
// to pay costs what it did. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a416a25-56a6-4ab7-9832-4c3f2ceacc73",
		Name:         "Hanna",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Spells you cast cost {1} less to cast.", effects.YourSpell()),
		},
	})
}
