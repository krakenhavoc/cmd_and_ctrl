package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grotesque Mutation — Instant {1}{B} (Shadows over Innistrad, #5543):
//
//	"Target creature gets +3/+1 and gains lifelink until end of turn.
//	 (Damage dealt by the creature also causes its controller to gain
//	 that much life.)"
//
// Interjection's pump-and-keyword body (socB27TargetGetsAndGains) at +3/+1
// and lifelink.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "058a8475-649f-433a-b258-42bc03bf40ba",
		Name:         "Grotesque Mutation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 1, "lifelink")), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve:    effects.SocB27TargetGetsAndGains(3, 1, "lifelink", "Grotesque Mutation"),
	})
}
