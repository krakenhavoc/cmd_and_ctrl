package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_life_upkeeps_9493_test.go — conformance cases for
// a cumulative upkeep that pays life (#9493, game.FootprintMayPayLife),
// paid and declined (TestFootprintStepsDoOnlyWhatTheyDeclare runs them).

// l9493MorinfenStep is Morinfen's cumulative upkeep step, with the tail its
// card registered.
func l9493MorinfenStep() effects.Applier {
	spec, ok := effects.Lookup(effectstest.OracleByName("Morinfen"))
	if !ok {
		panic("Morinfen is not registered")
	}
	for _, row := range spec.Triggered {
		if row.Keyword != game.KeywordCumulativeUpkeep {
			continue
		}
		steps, ok := effects.DoStepsOf(row.Effect)
		if !ok || len(steps) != 1 {
			panic("Morinfen's cumulative upkeep is not one Do step")
		}
		return steps[0]
	}
	panic("Morinfen has no cumulative upkeep")
}

// l9493Ages puts n age counters on the source.
func l9493Ages(n int) func(*testing.T, *game.Game, *game.Player, uuid.UUID) {
	return func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == src {
				if c.Counters == nil {
					c.Counters = map[string]int{}
				}
				c.Counters[game.CounterAge] = n
			}
		}
	}
}

func init() {
	morinfen := l9493MorinfenStep()
	for name, c := range map[string]conformanceCase{
		// Two age counters after the step's own: 3 life, paid.
		"CumulativeUpkeepStep:life paid": {step: morinfen, setup: l9493Ages(2)},
		// More age counters than the controller has life: it can't be
		// paid (CR 119.4), so the source is sacrificed.
		"CumulativeUpkeepStep:life declined": {step: morinfen, setup: l9493Ages(500)},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// The step's declaration says what the payment can cost, and it refuses
// a player whose life total can't change.
func TestMayPayLifeStepDeclaresTheCostOfItsCounters(t *testing.T) {
	steps, ok := effects.StepFootprints(l9493MorinfenStep())
	if !ok {
		t.Fatal("Morinfen's cumulative upkeep declares no footprint")
	}
	var pay *game.FootprintStep
	for i := range steps {
		if steps[i].Kind == game.FootprintMayPayLife {
			pay = &steps[i]
		}
	}
	if pay == nil || pay.N != 1 || pay.Counter != game.CounterAge {
		t.Fatalf("no may-pay-life step of 1 per age counter in %+v", steps)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.PushBattlefieldCreature(g, me.ID)
	card := effectstest.CardByID(g, src)
	item := game.NewTriggeredItem(&card, "Footprint probe")
	item.ID = uuid.New()
	g.WithWriteLock(func() { _, ok = footprintDeclarationOfSteps(g, item, steps) })
	if !ok {
		t.Fatal("refused on a plain board")
	}
}
