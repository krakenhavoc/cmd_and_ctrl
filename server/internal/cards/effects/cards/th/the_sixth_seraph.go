package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Sixth Seraph — Legendary Creature — Angel {3}{W}{W}, 3/6 (Unknown Event,
// S82 gap7 f077, #6479):
//
//	"Flying
//	 Artifact spells you cast have demonstrate. (Whenever you cast an artifact
//	 spell, you may copy it. If you do, choose an opponent to also copy it. Each
//	 copy becomes a token.)"
//
// Silverquill Lecturer's grant of demonstrate (a trigger on the battlefield
// watching the controller's casts) for artifact spells: each such cast offers
// the "you may" as the trigger resolves (CR 702.144a); a spell that also prints
// demonstrate triggers a second time. The copies are tokens (CR 707.10f) and are
// not cast, so they do not demonstrate again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "357f32bb-b33d-4903-9113-fa9048b1a822",
		Name:            "The Sixth Seraph",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.GapB45GrantsDemonstrate("The Sixth Seraph", func(spell game.Card, _ *game.Card, _ *game.Game) bool {
				return spell.IsArtifact()
			}),
		},
	})
}
