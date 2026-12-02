package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unforge — Instant {2}{R} (Darksteel, S82 OLD gap batch d068, #5605):
//
//	"Destroy target Equipment. If that Equipment was attached to a creature, Unforge
//	 deals 2 damage to that creature."
//
// Turn to Dust's destruction, with the host read before the destruction unattaches
// the Equipment (OldD068Unforge): the creature is dealt 2 damage even if the
// Equipment is indestructible.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fa360a9d-3cff-4833-9ce2-b2f53d26127f",
		Name:         "Unforge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target Equipment", effects.HasSubtype("Equipment")),
		OnResolve:    effects.OldD068Unforge,
	})
}
