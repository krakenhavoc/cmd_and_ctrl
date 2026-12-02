package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clown Extruder — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Create a 1/1 white Clown Robot artifact creature token."
//
// An Attraction (ADR 0207): the lit numbers come from the printing, the visit is
// the roll-to-visit trigger (CR 702.159a). The token is the printed Clown Robot.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "71da6074-227a-4561-be1f-13477266f2be",
		Name:         "Clown Extruder",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Clown Extruder", effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Clown Robot artifact"), N: 1})),
		},
	})
}
