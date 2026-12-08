package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blue Elemental Blast — Instant {U} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"Choose one —
//	 • Counter target red spell.
//	 • Destroy target red permanent."
//
// Red Elemental Blast's mirror: "red" is in the target clause of both modes, so
// a spell or permanent that is not red is not a legal target. Colour is read
// through the layers (a spell or permanent's effective colours).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "65e1558c-6b09-4ddc-b520-f19f4fb972af",
		Name:         "Blue Elemental Blast",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.Mode("Counter target red spell.", effects.TargetSpell("target red spell", effects.OfColor("R"))),
			effects.Mode("Destroy target red permanent.", effects.TargetPermanent("target red permanent", effects.OfColor("R"))),
		),
		OnResolve: effects.OldB905CounterSpellOrDestroyPermanent,
	})
}
