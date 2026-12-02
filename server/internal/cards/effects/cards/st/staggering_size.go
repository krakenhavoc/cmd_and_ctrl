package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Staggering Size — Instant {1}{G} (The Lost Caverns of Ixalan, #4470):
//
//	"Target creature gets +3/+3 and gains trample until end of turn."
//
// Interjection's body with +3/+3 and trample (socB27TargetGetsAndGains):
// a pump and a keyword grant locked to the target at resolution (CR
// 611.2c) that end in the cleanup step (CR 514.2). A target that is no
// longer legal gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "57bda813-ad4b-40ab-aa35-3f8343ff8668",
		Name:         "Staggering Size",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3, "trample")), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve:    effects.SocB27TargetGetsAndGains(3, 3, "trample", "Staggering Size"),
	})
}
