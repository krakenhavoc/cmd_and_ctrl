package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gnome-Made Engine — Host Artifact Creature — Construct {4}, 2/2 (Unstable,
// #6479 f154):
//
//	"When this creature enters, create a 1/1 colorless Gnome artifact
//	 creature token."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "50e6558d-5a70-4c12-9c3e-a9657ef26222",
		Name:         "Gnome-Made Engine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Gnome-Made Engine — create a 1/1 colorless Gnome artifact creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Gnome artifact"), N: 1}))),
		},
	})
}
