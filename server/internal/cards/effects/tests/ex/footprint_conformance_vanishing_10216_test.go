package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_vanishing_10216_test.go — vanishing's upkeep step
// (#10216), with time counters to remove, and Carmen's return
// (TestFootprintStepsDoOnlyWhatTheyDeclare runs them), and the
// declaration its last-counter row makes.

func v10216Time(n int) func(*testing.T, *game.Game, *game.Player, uuid.UUID) {
	return func(_ *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == src {
				if c.Counters == nil {
					c.Counters = map[string]int{}
				}
				c.Counters[game.CounterTime] = n
			}
		}
	}
}

func init() {
	for name, c := range map[string]conformanceCase{
		"VanishingUpkeepStep:counters": {step: effects.VanishingUpkeepStep{}, setup: v10216Time(3)},
		// Carmen, Cruel Skymarcher's return, beside the source's power.
		"ReturnTargetUpToSourcePower": {step: effects.ReturnTargetUpToSourcePower{}, graveyardTarget: "{1}", stamped: true},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// Every row that declares CounterWatch.LastRemoved sees only the last
// counter of that kind leaving its own object: never a counter put on it,
// a removal that leaves some, another kind, or another object.
func TestLastRemovedCounterRowsSeeOnlyTheLastOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			kind := r.CounterWatch.LastRemoved
			if kind == "" {
				continue
			}
			declared++
			if !r.CounterWatch.OnSelf {
				t.Errorf("%s row %d declares LastRemoved without OnSelf", spec.Name, i)
			}
			self := game.Card{InstanceID: uuid.New(), Name: spec.Name, TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID,
				Counters: map[string]int{kind: 2}}
			for _, on := range []uuid.UUID{self.InstanceID, uuid.New()} {
				for _, label := range []string{kind, game.CounterPlusOne, "charge"} {
					for _, amount := range []int{0, 1, 2, 3} {
						for _, actor := range []uuid.UUID{me.ID, opp.ID} {
							if on == self.InstanceID && label == kind && amount == 0 {
								continue // the last one going: what it watches
							}
							var hit bool
							g.WithWriteLock(func() {
								hit = r.AppliesTo(game.Event{Kind: game.EventCounterPlaced, CardID: on, Target: on, Actor: actor,
									Label: label, Amount: amount, Seq: 1 << 40}, &self, game.Characteristic{}, g)
							})
							if hit {
								t.Errorf("%s row %d matches a %s counter event (amount %d) on %v", spec.Name, i, label, amount, on == self.InstanceID)
							}
						}
					}
				}
			}
		}
	}
	if declared == 0 {
		t.Fatal("no row declares CounterWatch.LastRemoved: the test has lost sight of vanishing")
	}
}
