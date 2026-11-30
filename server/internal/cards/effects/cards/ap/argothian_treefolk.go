package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Argothian Treefolk — Creature — Treefolk {3}{G}{G}, 3/5 (Antiquities, S82 OLD b888, #5640):
//
//	"Prevent all damage that would be dealt to this creature by artifact sources."
//
// A CR 615 prevention judged on the damage source's types as it deals the damage: artifact creatures, artifact
// noncreature sources and artifact spells alike.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3aaef18-dc32-40d6-b48c-f957aa31247f",
		Name:         "Argothian Treefolk",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.OldB888PreventDamageToThisFromArtifactSources("Argothian Treefolk — prevent all damage that would be dealt to this creature by artifact sources"),
		},
	})
}
