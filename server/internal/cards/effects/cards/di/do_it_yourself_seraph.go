package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Do-It-Yourself Seraph — {4}{W}{W} Artifact Creature — Cyborg Angel 4/4
// (Unfinity: The List, S82 seam S11-01, #6479):
//
//	"Flying
//	 Whenever this creature attacks, you may search your library for an
//	 artifact card, exile it, then shuffle.
//	 This creature has the text box of each card exiled with this creature
//	 in addition to its own."
//
// The attack trigger exiles the card linked to this Seraph OBJECT (CR
// 607.2a), so a Seraph that leaves and comes back is a new object with no
// claim on what it exiled before (CR 400.7). The static is a layer-6 grant
// of each linked card's whole text box (game.GiveTextBoxOf, ADR 0155's
// 2026-12-09 amendment): its keywords, its activated, mana and triggered
// abilities, its static abilities, replacements and cost modifiers, each
// with the Seraph as "this creature" and its controller as "you" (CR
// 201.5b). A card that leaves exile stops lending at once.
//
// No simplification.
func init() {
	const name = "Do-It-Yourself Seraph"
	effects.Register(effects.Spec{
		OracleID:        "d69a899e-a77b-40eb-a9e0-2d9c5056122d",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverThisAttacks(name+" — you may search your library for an artifact card, exile it, then shuffle",
				effects.SearchLibraryForArtifactExileLinked(name+" — search your library for an artifact card")), game.Purpose{}),
		},
		Static: []game.StaticAbility{
			effects.HasTextBoxOfCardsExiledWithThis(name + " has the text box of each card exiled with it in addition to its own."),
		},
	})
}
