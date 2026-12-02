package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Feral Throwback — Creature — Beast {4}{G}{G}, 3/3 (Legions, S82 OLD gap batch
// d033, #5609):
//
//	"Amplify 2 (As this creature enters, put two +1/+1 counters on it for each
//	 Beast card you reveal in your hand.)
//	 Provoke (Whenever this creature attacks, you may have target creature
//	 defending player controls untap and block it if able.)"
//
// Amplify (CR 702.38a) is the as-enters reveal of Beast cards, two counters on
// the entry for each; provoke (CR 702.39a) is its own optional attack trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "edb2d86f-d2c6-4230-a37d-b01210a99a32",
		Name:         "Feral Throwback",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Amplify("Feral Throwback", 2, "Beast")},
		Triggered:    []game.TriggeredAbility{effects.Provoke()},
	})
}
