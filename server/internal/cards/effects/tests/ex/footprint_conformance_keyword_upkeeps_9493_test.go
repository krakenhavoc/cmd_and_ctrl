package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_keyword_upkeeps_9493_test.go — a conformance case
// for each keyword upkeep step #9493 declares (cumulative upkeep, echo,
// fading), each paid and declined, or with a counter and without
// (TestFootprintStepsDoOnlyWhatTheyDeclare runs them).

// k9493RemoraStep is Mystic Remora's cumulative upkeep step, with the tail
// its card registered.
func k9493RemoraStep() effects.Applier {
	spec, ok := effects.Lookup(effectstest.OracleByName("Mystic Remora"))
	if !ok {
		panic("Mystic Remora is not registered")
	}
	for _, row := range spec.Triggered {
		if row.Keyword != game.KeywordCumulativeUpkeep {
			continue
		}
		steps, ok := effects.DoStepsOf(row.Effect)
		if !ok || len(steps) != 1 {
			panic("Mystic Remora's cumulative upkeep is not one Do step")
		}
		return steps[0]
	}
	panic("Mystic Remora has no cumulative upkeep")
}

func k9493Fade(n int) func(*testing.T, *game.Game, *game.Player, uuid.UUID) {
	return func(t *testing.T, g *game.Game, _ *game.Player, src uuid.UUID) {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == src {
				if c.Counters == nil {
					c.Counters = map[string]int{}
				}
				c.Counters[game.CounterFade] = n
			}
		}
	}
}

func init() {
	remora := k9493RemoraStep()
	echo := effects.EchoStep{Label: "Conformance Gargoyle — echo {1}", Mana: "{1}"}
	for name, c := range map[string]conformanceCase{
		"CumulativeUpkeepStep:paid":     {step: remora, board: conformancePlains},
		"CumulativeUpkeepStep:declined": {step: remora},
		"EchoStep:paid":                 {step: echo, board: conformancePlains},
		"EchoStep:declined":             {step: echo},
		"FadingUpkeepStep:counter":      {step: effects.FadingUpkeepStep{}, setup: k9493Fade(2)},
		"FadingUpkeepStep:sacrifice":    {step: effects.FadingUpkeepStep{}, setup: k9493Fade(0)},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// The boards on which the fading step isn't what its declaration says: a
// permanent linked to the source can read its fade counters.
func TestFadingStepRefusesALinkedPermanent(t *testing.T) {
	for name, c := range map[string]struct {
		linked  bool
		refuses bool
	}{
		"no Saproling":  {},
		"its Saproling": {linked: true, refuses: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushBattlefieldCreature(g, me.ID)
			g.WithWriteLock(func() {
				k9493Fade(3)(t, g, me, src)
				if c.linked {
					g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: uuid.New(), Name: "Saproling",
						TypeLine: "Token Creature — Saproling", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
						CreatedWith: game.PermissionCardRef{ID: src}})
				}
			})
			card := effectstest.CardByID(g, src)
			item := game.NewTriggeredItem(&card, "Footprint refusal probe")
			item.ID = uuid.New()
			steps, ok := effects.StepFootprints(effects.FadingUpkeepStep{})
			if !ok {
				t.Fatal("the step declares no footprint")
			}
			g.ReadSnapshot(func() {})
			g.WithWriteLock(func() { _, ok = footprintDeclarationOfSteps(g, item, steps) })
			if ok == c.refuses {
				t.Errorf("described %v, want %v", ok, !c.refuses)
			}
		})
	}
}
