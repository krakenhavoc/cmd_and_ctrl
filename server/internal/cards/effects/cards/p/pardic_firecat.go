package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pardic Firecat — Creature — Elemental Cat {3}{R}, 2/3 (Odyssey, S82 gap batch
// d018, #5613):
//
//	"Haste
//	 If this card is in a graveyard, effects from spells named Flame Burst count
//	 it as a card named Flame Burst."
//
// The second line is a name alias every count of "cards named Flame Burst in
// graveyards" reads (GraveyardCountsAsNamed, which S82OldB276NamedInGraveyard
// asks of every card), so Flame Burst's own count sees a Pardic Firecat in any
// graveyard.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c6498ec5-fbbc-472a-9b40-5481e49efe79",
		Name:            "Pardic Firecat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
	})
}
