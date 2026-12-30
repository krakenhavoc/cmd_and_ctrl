package testsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_artifact_pump_9883_test.go — a conformance case for
// the step #9883 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs it):
// Pyreswipe Hawk's +X/+0, X the greatest mana value among its controller's
// artifacts, with a {3} artifact on the board.
func init() {
	const name = "ThisGetsGreatestArtifactManaValueUntilEOT"
	if _, taken := footprintConformanceCases[name]; taken {
		panic("two conformance cases named " + name)
	}
	footprintConformanceCases[name] = conformanceCase{
		step:  effects.ThisGetsGreatestArtifactManaValueUntilEOT{Label: "probe pump"},
		pumps: true,
		board: func(g *game.Game, me *game.Player) {
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Conformance Idol",
				TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
		},
	}
}
