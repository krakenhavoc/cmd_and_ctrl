package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mycoid Resurrection — Sorcery {4}{B}{G} (Alchemy: Lost Caverns of Ixalan,
// S82 GAP7 f124, #6479):
//
//	"Fathomless descent — Each creature card in your graveyard perpetually
//	 gets +X/+X, where X is the number of permanent cards in your graveyard.
//	 Then return a creature card from your graveyard to the battlefield."
//
// X is counted as the spell resolves (the permanent cards in your graveyard,
// the creature cards among them included) and every creature card there gets
// one perpetual +X/+X (S7-04); then you choose one creature card and return
// it, so a creature card that was just made bigger comes back bigger. With no
// creature card in the graveyard it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee2cd22f-d159-42a2-bbe1-a7d53c0d658f",
		Name:         "Mycoid Resurrection",
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.Gap7F124MycoidResurrection,
	})
}
