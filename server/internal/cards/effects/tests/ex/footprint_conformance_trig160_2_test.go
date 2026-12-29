package testsex

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// footprint_conformance_trig160_2_test.go — a conformance case for the step
// #10105 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs it): Hornet
// Nest's "create that many" Insects, the number the triggering damage.
func init() {
	const name = "CreateThatManyTokens"
	if _, taken := footprintConformanceCases[name]; taken {
		panic("two conformance cases named " + name)
	}
	footprintConformanceCases[name] = conformanceCase{step: effects.CreateThatManyTokens{Template: effects.TokenCard("1/1 green Insect with flying and deathtouch")}, damaged: true}
}
