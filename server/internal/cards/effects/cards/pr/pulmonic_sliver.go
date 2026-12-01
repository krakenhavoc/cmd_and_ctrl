package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const pulmonicSliverGrant = "pulmonic-sliver/library"

// Pulmonic Sliver — Creature — Sliver {3}{W}{W}, 3/3 (Secret Lair Drop):
//
//	"All Sliver creatures have flying.
//	 All Slivers have "If this permanent would be put into a graveyard, you may put it
//	 on top of its owner's library instead.""
//
// A layer-6 flying grant to every Sliver creature (Horned Sliver's shape) and a granted
// replacement effect (ADR 0093): Gravebane Zombie's self replacement of the move from
// the battlefield to a graveyard (CR 614.6), made optional ("you may", asked of the
// Sliver's controller) and redirected to the top of its owner's library. A token that
// would be put into a graveyard has nowhere to go and ceases to exist.
//
// No simplification.
func init() {
	repl := effects.S82OldB810DiesToTopOfLibraryInstead("Pulmonic Sliver: you may put it on top of its owner's library instead of into a graveyard")
	repl.Optional = true
	repl.PromptQuestion = "Put this permanent on top of its owner's library instead of into a graveyard?"
	effects.Register(effects.Spec{
		OracleID:     "f578465d-f3a5-48da-bcab-cffbbdd88be8",
		Name:         "Pulmonic Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:          pulmonicSliverGrant,
			Replacements: []game.ReplacementEffect{repl},
			Text:         "If this permanent would be put into a graveyard, you may put it on top of its owner's library instead.",
		}},
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, "flying"),
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, pulmonicSliverGrant),
		},
	})
}
