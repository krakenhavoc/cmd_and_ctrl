package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Agent of Acquisitions — Artifact Creature — Construct {2}, 2/1
// (Conspiracy, #5557):
//
//	"Draft this card face up.
//	 Instead of drafting a card from a booster pack, you may draft each
//	 card in that booster pack, one at a time. If you do, turn this card
//	 face down and you can't draft cards for the rest of this draft
//	 round. (You may look at booster packs passed to you.)"
//
// Both lines work during the draft and are C2's draft's
// (internal/draft/conspiracy_flow.go, #6102, CR 905.2c). In a game it is
// a 2/1 with no abilities.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "19047c4b-0106-455d-ab71-68cabfae7404",
		Name:         "Agent of Acquisitions",
		Completeness: effects.CompletenessFull,
	})
}
