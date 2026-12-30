package testsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_entered_subtype_8724_test.go — the conformance
// case for #8724's EnteredHasSubtype (TestFootprintStepsDoOnlyWhatTheyDeclare
// runs it): "if that <subtype> …", read off the object the triggering
// event names (the probe's subject is an Elf).
func init() {
	for name, c := range map[string]conformanceCase{
		"If:the entered object's subtype": {subject: true, step: effects.If{Cond: effects.EnteredHasSubtype{Subtype: "Elf"},
			Then: []effects.Applier{effects.CounterOnThis{Kind: game.CounterPlusOne, N: 2}}}},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}
