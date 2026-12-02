package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Krosan Archer — Creature — Centaur Archer {3}{G}, 2/3 (Odyssey, S82 gap batch
// d015, #5613):
//
//	"Reach
//	 {G}, Discard a card: This creature gets +0/+2 until end of turn."
//
// A discard-and-mana cost (paid on activation, CR 602.2b) for a toughness pump
// on the creature itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "be886ff5-e004-420f-b7d5-01f1ab5021cb",
		Name:            "Krosan Archer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, Discard a card: This creature gets +0/+2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.Plus(effects.ManaCost("{G}"), effects.DiscardACard()),
			Effect:  effects.ThisGetsUntilEndOfTurn(0, 2, "Krosan Archer — +0/+2 until end of turn"),
		}},
	})
}
