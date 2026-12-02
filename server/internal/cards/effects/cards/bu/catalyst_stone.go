package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Catalyst Stone — Artifact {2} (Odyssey, S82 gap batch d011, #5613):
//
//	"Flashback costs you pay cost {2} less.
//	 Flashback costs your opponents pay cost {2} more."
//
// Two cost modifiers gated on a cast that claims the flashback alternative cost
// (CostQuery.AltFlashback), so a graveyard cast under another permission is not
// affected. The reduction spends against generic mana only (CR 118.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d32f7af3-b371-4883-b619-5a569767ff89",
		Name:         "Catalyst Stone",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(2, "Flashback costs you pay cost {2} less.", effects.YourSpell(), effects.OldD011ItsFlashbackCost()),
			effects.CostsMore(2, "Flashback costs your opponents pay cost {2} more.", effects.OpponentsSpell(), effects.OldD011ItsFlashbackCost()),
		},
	})
}
