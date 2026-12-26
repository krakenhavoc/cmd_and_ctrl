package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Felling Blow — Sorcery {2}{G} (Foundations, #4465):
//
//	"Put a +1/+1 counter on target creature you control. Then that creature
//	 deals damage equal to its power to target creature an opponent
//	 controls."
//
// Knockout Maneuver's text and body (counterOnYourCreatureThenBite). Two
// target clauses, read positionally: slot 0 gets the counter and then deals
// the damage, slot 1 takes it. The power read includes the new counter. A
// creature of yours that left in response gets no counter and deals
// nothing; a recipient that left takes nothing, but your creature still gets
// its counter (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fbfa19ca-98bb-4c7d-a04e-920a8aafb031",
		Name:         "Felling Blow",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.CounterThenBitePurpose(1), // one-sided fight after its counter (#4734, #8308)
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		),
		OnResolve: effects.CounterOnYourCreatureThenBite(),
	})
}
