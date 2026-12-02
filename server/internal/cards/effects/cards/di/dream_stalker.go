package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dream Stalker — Creature — Illusion {1}{U}, 1/5 (Time Spiral, S82 OLD gap
// batch d094, #5596):
//
//	"When this creature enters, return a permanent you control to its owner's
//	 hand."
//
// Cache Raiders' return over any permanent you control, no target: picked as
// the trigger resolves, the Stalker itself included (and the only choice when
// it is alone).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6e67551b-1f6e-4ef4-9baf-520607b8cb61",
		Name:         "Dream Stalker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Dream Stalker — return a permanent you control", effects.Do(effects.ReturnOneYouControl{
				Question: "Dream Stalker — return a permanent you control to its owner's hand",
			})),
		},
	})
}
