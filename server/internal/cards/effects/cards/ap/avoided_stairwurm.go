package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Avoided Stairwurm — Artifact Creature — Wurm {B}, 5/5 (Alchemy: Forgotten
// Realms, S82 GAP7 f095, #6479):
//
//	"Menace
//	 This creature gets -1/-1 for each creature card in your library."
//
// A layer 7c modifier on itself that counts the creature cards in its
// controller's library as the layers are computed; the pass reruns whenever
// a library's size changes (the Isleback Spawn watch), so a draw, a mill or a
// search shows at once. The 5/5 can go to 0 toughness and die to the
// state-based action (CR 704.5f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ff5f333a-9294-4c1f-b3f4-4dfed78c639c",
		Name:            "Avoided Stairwurm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Static:          []game.StaticAbility{effects.OldF095StairwurmShrinks()},
	})
}
