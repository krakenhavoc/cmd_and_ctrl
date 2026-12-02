package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moonring Mirror — Artifact {5} (Champions of Kamigawa, S82 OLD gap batch
// d113, #5603):
//
//	"Whenever you draw a card, exile the top card of your library face down.
//	 At the beginning of your upkeep, you may exile all cards from your hand
//	 face down. If you do, put all other cards you own exiled with this
//	 artifact into your hand."
//
// Duplicity's upkeep (S82OldB761DuplicityUpkeep: the other cards are the ones
// the artifact already holds, read before the hand goes, so the hand just
// exiled stays) and Kyren Archive's blind exile of the top card
// (OldB682ExileTopFaceDownLinked): every exile is face down, nobody may look at
// it (CR 406.3), and linked to this object (CR 607.2a, 400.7). Each card drawn
// triggers once, so drawing two exiles two.
//
// No simplification.
func init() {
	const name = "Moonring Mirror"
	effects.Register(effects.Spec{
		OracleID:     "037c49e4-39ca-4d72-8f5c-9adc5687601b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouDraw(name+" — exile the top card of your library face down", effects.OldB682ExileTopFaceDownLinked),
			effects.Optional(effects.AtYourUpkeep(name+" — you may exile your hand face down; if you do, put the other exiled cards into your hand", effects.S82OldB761DuplicityUpkeep),
				"Exile all cards from your hand face down?"),
		},
	})
}
