package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rapid Fire — Instant {3}{W} (Legends, S82 OLD batch 871):
//
//	"Cast this spell only before blockers are declared.
//	 Target creature gains first strike until end of turn. If it doesn't have
//	 rampage, that creature gains rampage 2 until end of turn. (Whenever the
//	 creature becomes blocked, it gets +2/+2 until end of turn for each creature
//	 blocking it beyond the first.)"
//
// The cast window is Berserker's Frenzy's (before combat, or in the beginning of
// combat or declare attackers step). First strike is granted first; rampage 2 is
// granted only if the creature has no rampage of any number as the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:           "63c7248e-a7a2-4e32-b4d2-55dbc63e51e5",
		Name:               "Rapid Fire",
		Completeness:       effects.CompletenessFull,
		CastCondition:      effects.OldB871BeforeBlockersAreDeclared,
		CastConditionLabel: "Cast this spell only before blockers are declared.",
		Targets:            effects.TargetCreature("target creature"),
		Purpose:            effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "first strike")), game.AnswerCombatGrant),
		OnResolve:          effects.OldB871RapidFire,
	})
}
