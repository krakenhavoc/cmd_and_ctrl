package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Krosan Avenger — Creature — Human Druid {2}{G}, 3/1 (Odyssey, S82 gap batch
// d015, #5613):
//
//	"Trample
//	 Threshold — {1}{G}: Regenerate this creature. Activate only if there are
//	 seven or more cards in your graveyard."
//
// Patchwork Gnomes' regenerate row with a mana cost, gated by an activation
// condition at seven cards (CR 602.5b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8991b367-6fc1-4de7-a1ee-4edb57c44fc2",
		Name:            "Krosan Avenger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Activated: []effects.ActivatedAbility{
			effects.OldD015ThresholdRow(effects.S82OldB510RegenerateRow("{1}{G}: Regenerate this creature.", effects.ManaCost("{1}{G}"))),
		},
	})
}
