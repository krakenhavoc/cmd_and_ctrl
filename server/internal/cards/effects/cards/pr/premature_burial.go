package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Premature Burial — Sorcery {1}{B} (Time Spiral, #5596):
//
//	"Destroy target nonblack creature that entered since your last turn ended."
//
// Doom Blade's destroy with a second restriction on the target
// (EnteredSinceYourLastTurnEnded): the creature's latest entry must come after
// the end of the caster's last finished turn (which is when the next turn
// began), so a creature that was already there before the caster's last turn
// ended is not a target, and one that entered during the caster's own turn, or
// during any turn since, is. The restriction is checked as the spell is cast and
// again as it resolves (CR 608.2b). A creature that left and returned is a new
// object (CR 400.7). Regeneration and indestructible apply to the destroy.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78d47e49-42bf-404d-b47b-3fbea765ca9a",
		Name:         "Premature Burial",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target nonblack creature that entered since your last turn ended", effects.NonBlack(), effects.EnteredSinceYourLastTurnEnded()),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
}
