package testsex

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// footprint_conformance_once_each_turn_9977_test.go — conformance cases for
// the steps #9977 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs them):
// "put that many +1/+1 counters on each creature you control", and that
// inside "Do this only once each turn" (Nykthos Paragon).
func init() {
	for name, c := range map[string]conformanceCase{
		"CounterOnEachCreatureYouControl:that-many": {step: effects.CounterOnEachCreatureYouControl{ThatMany: true}, damaged: true},
		"OnceEachTurn": {step: effects.OnceEachTurn{
			Done: "Conformance — done this turn",
			Then: []effects.Applier{effects.CounterOnEachCreatureYouControl{ThatMany: true}},
		}, damaged: true},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}
