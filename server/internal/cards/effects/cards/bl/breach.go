package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Breach — Instant {2}{B} (Urza's Saga, #5624):
//
//	"Target creature gets +2/+0 and gains fear until end of turn. (It
//	 can't be blocked except by artifact creatures and/or black
//	 creatures.)"
//
// Fanatical Strength's body (socB27TargetGetsAndGains) with fear: both
// halves land on the target if it is still legal (CR 608.2b) and end at
// cleanup. Fear is the canonical keyword the block check honours
// (CR 702.36a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3c412ae1-3499-41fa-b3c4-70131c9bf0bd",
		Name:         "Breach",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 0, "fear")), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve:    effects.SocB27TargetGetsAndGains(2, 0, "fear", "Breach"),
	})
}
