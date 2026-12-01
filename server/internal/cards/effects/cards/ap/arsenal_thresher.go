package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arsenal Thresher — Artifact Creature — Construct {2}{W/B}{U} 2/2 (Alara Reborn, #5586):
//
//	"As this creature enters, you may reveal any number of other artifact cards
//	 from your hand. This creature enters with a +1/+1 counter on it for each
//	 card revealed this way."
//
// An entry reveal that names any number of artifact cards in hand (none is a
// legal answer) and adds a +1/+1 counter per card to the entry itself, so the
// counters are on it as it arrives (CR 614.1c, 614.12).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "76bdc626-f51b-420a-ac5c-5ab33772fabe",
		Name:         "Arsenal Thresher",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldC021EntersRevealingArtifacts("Arsenal Thresher")},
	})
}
