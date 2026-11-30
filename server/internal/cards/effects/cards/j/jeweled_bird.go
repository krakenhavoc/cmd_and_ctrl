package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jeweled Bird — Artifact {1} (Arabian Nights, S82 OLD batch 891, #5641):
//
//	"Remove this card from your deck before playing if you're not playing for
//	 ante.
//	 {T}: Ante this artifact. If you do, put all other cards you own from the
//	 ante into your graveyard, then draw a card."
//
// The ante text is inert (docs/adding-cards.md, "Ante cards: built, with their
// ante text inert", #5724, CR 407): C2 has no ante zone, so the artifact is
// never anted and "if you do" never happens. The ability is a tap that does
// nothing, as the owner decided. The deck-building sentence is not an ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89f5b21c-18da-4071-bc42-9cdc433734bf",
		Name:         "Jeweled Bird",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Ante this artifact. If you do, put all other cards you own from the ante into your graveyard, then draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
}
