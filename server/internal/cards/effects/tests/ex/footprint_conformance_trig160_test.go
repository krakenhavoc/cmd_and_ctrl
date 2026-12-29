package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_trig160_test.go — conformance cases for the steps
// #10099 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs them).
func init() {
	exile, ok := game.TailRefByKey("attacking-tokens/kari-zev-exile-ragavan")
	if !ok {
		panic("Kari Zev's exile tail is not registered")
	}
	for name, c := range map[string]conformanceCase{
		// Mirko, Obsessive Theorist's return with a finality counter.
		"ReturnTargetWithACounter": {step: effects.ReturnTargetWithACounter{Counter: game.CounterFinality}, graveyardTarget: "{2}{G}"},
		// Kari Zev, Skyship Raider's Ragavan, tapped and attacking, exiled
		// at end of combat.
		"TappedAttackingTokensExiledAtEndOfCombat": {step: effects.TappedAttackingTokensExiledAtEndOfCombat{
			Template: effects.TokenCard("2/1 red Legendary Monkey named Ragavan"), N: 1, Label: "Kari Zev", Exile: exile}, attacked: true},
		// Strong, the Brutish Thespian's and Tato Farmer's rad counters.
		"YouGetRadCounters": {step: effects.YouGetRadCounters{N: 3}},
		// Purestrain Genestealer's "you may remove a +1/+1 counter from
		// it. If you do, search ...", off a source with two.
		"MayRemoveAPlusOneCounterToSearchBasicLand": {step: effects.MayRemoveAPlusOneCounterToSearchBasicLand{},
			setup: func(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
				if err := g.AddCounterForEffect(src, game.CounterPlusOne, 2); err != nil {
					t.Fatalf("+1/+1 counters on the source: %v", err)
				}
				conformanceForestInLibrary(t, g, me, src)
			}},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}
