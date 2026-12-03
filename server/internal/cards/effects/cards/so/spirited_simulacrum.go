package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spirited Simulacrum — Artifact Creature — Robot {4}, 2/1 (Alchemy:
// Edge of Eternities, S82 GAP7 batch f107, #6479):
//
//	"When this creature enters, seek a land card and put it onto the
//	 battlefield tapped.
//	 When this creature leaves the battlefield, seek a nonland card.
//	 Warp {4}"
//
// Both seeks are seek.go (seam S7-03). Warp is the shared alternative cost
// (CR 702.185): cast from hand for {4}, exiled at the next end step, which is
// the leaves-the-battlefield trigger as well; the later cast from exile is for
// the printed cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "482e9adf-aec0-44eb-9733-ccc8ff94c7c3",
		Name:             "Spirited Simulacrum",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Lands: 1, Tutors: 1},
		AlternativeCosts: []game.AlternativeCost{effects.Warp("{4}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Spirited Simulacrum — seek a land card and put it onto the battlefield tapped",
				effects.Do(effects.Seek{N: 1, Dest: game.ZoneBattlefield, Tapped: true, Match: func(c game.Card) bool { return c.IsLand() }})),
			effects.WhenThisLeaves("Spirited Simulacrum — seek a nonland card",
				effects.Do(effects.Seek{N: 1, Match: effects.SeekNonland})),
		},
	})
}
