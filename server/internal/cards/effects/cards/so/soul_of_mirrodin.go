package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soul of Mirrodin — {6} Artifact Creature — Spirit 6/6 (Unknown Event, S82
// gap7 f070, #6479):
//
//	"Trample
//	 {5}: Search your library for an artifact card with mana value 5 or less,
//	 put it onto the battlefield tapped, then shuffle.
//	 {5}, Exile Soul of Mirrodin from your graveyard: Search your library for
//	 an artifact card with mana value 5 or less, put it onto the battlefield
//	 tapped, then shuffle."
//
// Soul of Innistrad's shape: the same effect from the battlefield and, with
// the exile as a cost, from the graveyard.
//
// No simplification.
func init() {
	effect := func(g *game.Game, item *game.StackItem) error {
		return effects.SearchLibrary{
			Player:        item.Controller,
			Predicate:     func(c game.Card) bool { return c.IsArtifact() && c.ManaValue() <= 5 },
			Dest:          game.ZoneBattlefield,
			Limit:         1,
			Shuffle:       true,
			TappedOnEntry: true,
			Optional:      true,
			Reason:        "Soul of Mirrodin — an artifact card with mana value 5 or less, tapped",
		}.Apply(effects.NewContext(g, item))
	}
	purpose := game.Purpose{Tutors: 1, Answers: game.AnswerValue}
	effects.Register(effects.Spec{
		OracleID:        "f5a9183c-a553-4a4c-b31d-253114db5d76",
		Name:            "Soul of Mirrodin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{5}: Search your library for an artifact card with mana value 5 or less, put it onto the battlefield tapped, then shuffle.",
				Purpose: purpose,
				Cost:    effects.ManaCost("{5}"),
				Effect:  effect,
			},
			{
				Label:   "{5}, Exile Soul of Mirrodin from your graveyard: Search your library for an artifact card with mana value 5 or less, put it onto the battlefield tapped, then shuffle.",
				Purpose: purpose,
				Cost:    effects.Plus(effects.ManaCost("{5}"), effects.ExileThis()),
				Zones:   []game.ZoneKind{game.ZoneGraveyard},
				Effect:  effect,
			},
		},
	})
}
