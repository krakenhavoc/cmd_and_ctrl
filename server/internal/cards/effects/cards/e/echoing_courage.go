package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Echoing Courage — Instant {1}{G} (Conspiracy, S82 gap batch c015, #5557):
//
//	"Target creature and all other creatures with the same name as that
//	 creature get +2/+2 until end of turn."
//
// Bile Blight's set at +2/+2: the target is a real target (CR 115.1), the others
// are not; the set is the target plus every other creature sharing its
// post-layer name as the spell resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "359db1e6-bed9-412f-9e7c-f827ff6f2229",
		Name:         "Echoing Courage",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)), game.AnswerPump),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve:    effects.OldC015BoostTargetAndSameName(2, 2, "Echoing Courage — +2/+2 until end of turn"),
	})
}
