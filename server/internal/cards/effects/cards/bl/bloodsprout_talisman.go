package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bloodsprout Talisman — Artifact {B}{G} (Alchemy: Dominaria United, S82
// GAP7 f119, #6479):
//
//	"Bloodsprout Talisman enters tapped.
//	 {T}, Pay 1 life: Choose a nonland card in your hand. It perpetually gains
//	 "This spell costs {1} less to cast.""
//
// The life is a cost; the pick is a choice made as the ability resolves and
// stays hidden, and the cost reduction is the card's own (S7-04).
//
// No simplification.
var bloodsproutTalismanPick = effects.Gap7ChooseInHand("choose-cards/gap7-f119-bloodsprout-talisman-cost",
	"Bloodsprout Talisman — choose a nonland card in your hand; it perpetually gains \"This spell costs {1} less to cast\"",
	func(c game.Card) bool { return !c.IsLand() },
	effects.Gap7PerpetualMods("Bloodsprout Talisman", game.PerpetualCostLessMod(1)))

func init() {
	effects.Register(effects.Spec{
		OracleID:     "761c1f3d-e5e0-43cc-8c27-c4ced68b381b",
		Name:         "Bloodsprout Talisman",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Pay 1 life: Choose a nonland card in your hand. It perpetually gains \"This spell costs {1} less to cast.\"",
			Cost:    effects.Plus(effects.TapCost(), effects.PayLife(1)),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  bloodsproutTalismanPick,
		}},
	})
}
