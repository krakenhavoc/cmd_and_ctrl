package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Fury — Instant {G} (Tempest, #5628):
//
//	"Buyback {4} (You may pay an additional {4} as you cast this spell.
//	 If you do, put this card into your hand as it resolves.)
//	 Target creature gets +2/+2 until end of turn."
//
// Artful Maneuver's pump (boostTheTargetUntilEOT at +2/+2, ending in the
// cleanup step, CR 514.2) with Capsize's buyback (CR 702.27a). A target
// that left in response means the spell doesn't resolve (CR 608.2b) and
// goes to the graveyard, buyback paid or not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "557d2af0-04c5-461d-826b-7208c4535dc2",
		Name:          "Elvish Fury",
		Completeness:  effects.CompletenessFull,
		Purpose:       effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)), game.AnswerPump),
		Targets:       effects.TargetCreature("target creature"),
		OptionalCosts: []game.AdditionalCost{effects.Buyback("{4}")},
		OnResolve:     effects.BoostTheTargetUntilEOT(2, 2, "Elvish Fury — +2/+2"),
	})
}
