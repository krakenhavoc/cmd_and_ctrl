package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Warhorn Blast — Instant {4}{W} (Kaldheim, #5505):
//
//	"Creatures you control get +2/+1 until end of turn.
//	 Foretell {2}{W}"
//
// Inspired Charge's team pump, plus the shared foretell special action
// (CR 702.143). The set of creatures is locked in as it resolves
// (CR 611.2c), so one that enters later gets nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "8106606c-9a1c-44b2-a9bf-3f189ce050ef",
		Name:           "Warhorn Blast",
		Purpose:        game.Purpose{Answers: game.AnswerPump}, // #4734 slice 6
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Foretell("{2}{W}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BoostUntilEOT{
				Match:     effects.And(effects.Creature(), effects.YouControl()),
				Power:     2,
				Toughness: 1,
				Label:     "Warhorn Blast — +2/+1",
			}.Apply(ctx)
		},
	})
}
