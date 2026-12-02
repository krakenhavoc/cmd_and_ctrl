package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fanatical Strength — Instant {1}{G} (Murders at Karlov Manor, #4469):
//
//	"Target creature gets +3/+3 and gains trample until end of turn."
//
// Staggering Size's body (socB27TargetGetsAndGains): both halves land on
// the target if it is still legal (CR 608.2b) and end at cleanup.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b92e97f5-a307-471f-be06-afa4fcdab757",
		Name:         "Fanatical Strength",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3, "trample")), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve:    effects.SocB27TargetGetsAndGains(3, 3, "trample", "Fanatical Strength"),
	})
}
