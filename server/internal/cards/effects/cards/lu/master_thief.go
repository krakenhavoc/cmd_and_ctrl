package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Master Thief — Creature — Human Rogue {2}{U}{U}, 2/2 (Magic 2012, S82 OLD gap
// batch c018, #5573):
//
//	"When this creature enters, gain control of target artifact for as long as
//	 you control this creature."
//
// Mind Flayer's shape with the artifact target: the duration is "as long as
// you control the source" (CR 611.2b), so the artifact goes home when the
// Thief leaves and when somebody else takes the Thief. A Thief that has
// already left, or changed hands, by the time the trigger resolves takes
// nothing.
//
// No simplification.
func init() {
	const name = "Master Thief"
	effects.Register(effects.Spec{
		OracleID:     "a32b8502-7427-48a5-a880-14516ff2fe77",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{EntersSteals: "artifact"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters(name+" — gain control of target artifact for as long as you control this creature",
					effects.GainControlOfTargetForAsLongAsYouControlThis(name)),
				effects.TargetPermanent("target artifact", effects.Artifact())),
		},
	})
}
