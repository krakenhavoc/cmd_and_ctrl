package testsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_suspect_goad_8686_test.go — #8686's step, Nelly
// Borca's "suspect target creature. Then goad all suspected creatures"
// (TestFootprintStepsDoOnlyWhatTheyDeclare runs these): once with only the
// target, and once beside a creature that was suspected already, which the
// step goads too.

func init() {
	for name, c := range map[string]conformanceCase{
		"SuspectTargetThenGoadSuspected":                 {step: effects.SuspectTargetThenGoadSuspected{}, target: true, suspects: true},
		"SuspectTargetThenGoadSuspected:other-suspected": {step: effects.SuspectTargetThenGoadSuspected{}, target: true, suspects: true, board: conformanceSuspectedBystander},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// conformanceSuspectedBystander puts a suspected creature on the third
// seat's side.
func conformanceSuspectedBystander(g *game.Game, _ *game.Player) {
	id := effectstest.PushBattlefieldCreature(g, g.Seats[2].ID)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			g.Battlefield.Cards[i].Suspected = true
		}
	}
}
