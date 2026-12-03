package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Widget Contraption — Artifact — Contraption (Unstable, S82 GAP7 f150, #6479):
//
//	"Whenever you crank this Contraption, it assembles a Contraption. (Put the
//	 top card of your Contraption deck face up onto one of your sprockets.)"
//
// This Contraption is the one assembling; it is no Rigger, so Steamflogger Boss does not double it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ae6fb3d8-0da3-4d4d-b7d6-131866e8ed0f",
		Name:         "Widget Contraption",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Widget Contraption", effects.Do(effects.Assemble{N: 1, ByThis: true})),
		},
	})
}
