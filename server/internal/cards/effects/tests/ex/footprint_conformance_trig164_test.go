package testsex

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// footprint_conformance_trig164_test.go — a conformance case for the step
// #10063 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs it): Polluted
// Cistern's loss of the card-type count its Build froze into the item.
func init() {
	const name = "EachOpponentLosesCardTypesMilled"
	if _, taken := footprintConformanceCases[name]; taken {
		panic("two conformance cases named " + name)
	}
	footprintConformanceCases[name] = conformanceCase{step: effects.EachOpponentLosesCardTypesMilled{}, amount: 3}
}
