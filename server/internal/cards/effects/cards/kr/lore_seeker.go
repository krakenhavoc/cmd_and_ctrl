package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lore Seeker — Artifact Creature — Construct {2}, 2/2 (Conspiracy, #5557):
//
//	"Reveal this card as you draft it. After you draft this card, you
//	 may add a booster pack to the draft. (Your next pick is from that
//	 booster pack. Pass it to the next player and it's drafted this draft
//	 round.)"
//
// The line works during the draft and is C2's draft's
// (internal/draft/conspiracy_flow.go, #6102, CR 905.2b): the pack is
// drawn from the draft's own pack source and is the drafter's next pick.
// In a game it is a 2/2 with no abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "19a3c505-b180-47cc-bef3-9e807a8a4a3d",
		Name:         "Lore Seeker",
		Completeness: effects.CompletenessFull,
	})
}
