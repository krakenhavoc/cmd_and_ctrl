package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Krosan Groundshaker — Creature — Beast {4}{G}{G}{G}, 6/6 (Onslaught, S82 gap
// batch d046, #5610):
//
//	"{G}: Target Beast creature gains trample until end of turn."
//
// Soraya the Falconer's grant over Beasts: the target is any Beast creature,
// read through the layered view (a changeling is one), and the keyword lasts
// until end of turn (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1300dc30-a089-41f5-b1a7-e4779ebb73ef",
		Name:         "Krosan Groundshaker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}: Target Beast creature gains trample until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "trample")),
			Cost:    effects.ManaCost("{G}"),
			Targets: effects.TargetCreature("target Beast creature", effects.HasSubtype("Beast")),
			Effect:  effects.EbTargetCreatureGainsUntilEOT("trample", "Krosan Groundshaker — trample until end of turn"),
		}},
	})
}
