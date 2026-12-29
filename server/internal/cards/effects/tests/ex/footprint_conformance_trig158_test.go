package testsex

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// footprint_conformance_trig158_test.go — a conformance case for the step
// #10063 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs it): a card
// that died returns from its graveyard to its owner's hand.
func init() {
	const name = "ReturnDiedThisToHand"
	if _, taken := footprintConformanceCases[name]; taken {
		panic("two conformance cases named " + name)
	}
	footprintConformanceCases[name] = conformanceCase{step: effects.ReturnDiedThisToHand{}, stamped: true, diedSource: true}
}
