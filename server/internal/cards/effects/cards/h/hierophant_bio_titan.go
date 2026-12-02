package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hierophant Bio-Titan — Creature — Tyranid {10}{G}{G}, 12/12 (Warhammer
// 40,000 Commander, S82 gap batch d125, #5486):
//
//	"Frenzied Metabolism — As an additional cost to cast this spell, you
//	 may remove any number of +1/+1 counters from among creatures you
//	 control. This spell costs {2} less to cast for each counter removed
//	 this way.
//	 Reach, vigilance, ward {2}
//	 Titanic — This creature can't be blocked by creatures with power 2
//	 or less."
//
// Frenzied Metabolism is the #6121 seam (counter_additional_cost.go):
// RemoveAnyNumberOfCountersAmongCost and CostsLessPerCounterRemoved. Titanic
// is Legolas Greenleaf's pair rule on the creature itself, read live when
// blockers are declared. Ward {2} is the catalog's ward trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f334c57b-0a57-4fbd-8798-948371d6589d",
		Name:            "Hierophant Bio-Titan",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "vigilance"},
		AdditionalCost:  effects.RemoveAnyNumberOfCountersAmongCost(game.CounterPlusOne, "creatures you control", effects.Creature()),
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessPerCounterRemoved("{2}", "Frenzied Metabolism — this spell costs {2} less to cast for each counter removed this way"),
		},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.PowerLE(2), "creatures with power 2 or less"),
		},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Hierophant Bio-Titan — ward {2}"),
		},
	})
}
