package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Painwracker Oni — Creature — Demon Spirit {3}{B}{B}, 5/4 (Champions of Kamigawa,
// S82 OLD gap batch d116, #5603):
//
//	"Fear
//	 At the beginning of your upkeep, sacrifice a creature if you don't control an
//	 Ogre."
//
// Fear is printed. The upkeep trigger is Gutwrencher Oni's, with a sacrifice in
// place of the discard: it always triggers, and as it resolves you sacrifice a
// creature of your choice (the Oni included) unless you control an Ogre. "Ogre" is
// a word of the card's text.
//
// No simplification.
func init() {
	const label = "Painwracker Oni — sacrifice a creature if you don't control an Ogre"
	effects.Register(effects.Spec{
		OracleID:        "4c033502-2005-4e13-96b6-3f8c0a4b6a81",
		Name:            "Painwracker Oni",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"fear"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(label, effects.SacrificeACreatureUnlessYouControl("Ogre", label)),
		},
	})
}
