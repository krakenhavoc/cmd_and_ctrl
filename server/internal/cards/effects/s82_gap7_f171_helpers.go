package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f171_helpers.go — shared shapes of gap7 batch f171 (#6479). A
// file of its own, so concurrent batches never collide.

// printedF171IncubatorDarkConfidantToken is Incubob's "Incubator Dark
// Confidant token": an Incubator (CR 111.10i) with "{2}: Transform this
// artifact." whose back face is Dark Confidant, except it's also a
// Phyrexian. The back face is Dark Confidant's printed characteristics with
// the Phyrexian subtype added, and its upkeep trigger, filed under the
// token's back-face key (ADR 0185).
func printedF171IncubatorDarkConfidantToken() TokenTemplate {
	return TokenTemplate{
		Slug: "incubator-dark-confidant",
		Card: game.Card{
			Name:     "Incubator",
			TypeLine: "Token Artifact — Incubator",
			// CR 704.5f: as on every Incubator, the printed size is known;
			// the back face is a 2/1.
			PrintedPTKnown: true,
		},
		Text: "{2}: Transform this artifact.",
		Activated: []game.ActivatedAbilityShape{{
			Label:   "{2}: Transform this artifact",
			Cost:    game.AbilityCost{Mana: "{2}"},
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  Do(TransformThis{}),
		}},
		Back: &TokenTemplate{
			Card: game.Card{
				Name:      "Dark Confidant",
				TypeLine:  "Token Creature — Human Wizard Phyrexian",
				ManaCost:  "{1}{B}",
				Colors:    []string{"B"},
				Power:     2,
				Toughness: 1,
			},
			Text: "At the beginning of your upkeep, reveal the top card of your library and put that card into your hand. You lose life equal to its mana value.",
			Triggered: []game.TriggeredAbility{
				AtYourUpkeep("Dark Confidant — reveal the top card of your library and put it into your hand", DarkConfidantFlip),
			},
		},
	}
}

// IncubatorDarkConfidantToken is Incubob's Incubator, front face up.
func IncubatorDarkConfidantToken() game.Card {
	return TokenFromCatalog(printedF171IncubatorDarkConfidantToken)
}

// ControlsACreature is "you control a creature" (Would You Have Done the
// Same?'s cast condition), the same test fin_b7_helpers.go makes.
func ControlsACreature(g *game.Game, controller uuid.UUID) bool {
	return controllerHasCreature(g, controller)
}
