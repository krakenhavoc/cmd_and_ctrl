package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leovold's Operative — Creature — Elf Rogue {2}{G}, 3/2 (Conspiracy: Take
// the Crown, #5540):
//
//	"Draft this card face up.
//	 As you draft a card, you may draft an additional card from that
//	 booster pack. If you do, turn this card face down, then pass the
//	 next booster pack without drafting a card from it. (You may look at
//	 that booster pack.)"
//
// Both lines work during the draft and are C2's draft's
// (internal/draft/conspiracy_flow.go, #6102, CR 905.2c). In a game it is
// a 3/2 with no abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8fedb2c2-fb13-4af1-b85e-714832562da7",
		Name:         "Leovold's Operative",
		Completeness: effects.CompletenessFull,
	})
}
