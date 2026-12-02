package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vulshok War Boar — Creature — Boar Beast {2}{R}{R}, 5/5 (Darksteel, S82 OLD gap
// batch d068, #5605):
//
//	"When this creature enters, sacrifice it unless you sacrifice an artifact."
//
// The Gitrog Monster's tax (SacrificeThisUnlessYouSacrificeA) on the enters
// trigger instead of the upkeep: a controller with an artifact chooses between
// sacrificing it and the Boar, one with none sacrifices the Boar. The Boar is no
// artifact, so it can't pay for itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4641e86f-5370-4b25-bd76-07bea856c032",
		Name:         "Vulshok War Boar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Vulshok War Boar — sacrifice it unless you sacrifice an artifact",
				effects.SacrificeThisUnlessYouSacrificeA("Vulshok War Boar", "an artifact", effects.Artifact(), effects.OldD068SacrificeAnArtifactOrThisAnswer)),
		},
	})
}
