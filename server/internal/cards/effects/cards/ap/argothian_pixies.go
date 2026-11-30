package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Argothian Pixies — Creature — Faerie {1}{G}, 2/1 (Antiquities, S82 OLD b888, #5640):
//
//	"This creature can't be blocked by artifact creatures.
//	 Prevent all damage that would be dealt to this creature by artifact creatures."
//
// A block rule on itself (Basalt Golem's) and a CR 615 prevention judged on the damage source's types as it
// deals the damage, so an artifact that is a creature only for the turn counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bbf183bc-d502-4432-8202-f29f60c08396",
		Name:         "Argothian Pixies",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.And(effects.Creature(), effects.Artifact()), "artifact creatures"),
		},
		Replacements: []game.ReplacementEffect{
			effects.OldB888PreventDamageToThisFromArtifactCreatures("Argothian Pixies — prevent all damage that would be dealt to this creature by artifact creatures"),
		},
	})
}
