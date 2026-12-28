package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_dies_moves_8743_test.go — a conformance case for
// each step #8743 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs them),
// and the boards each refuses.

var (
	d8743Enchantment = effects.ReturnThisAs{
		As: game.EntersAs{Types: []string{"Enchantment"}, Label: "Conformance — it's an enchantment"}, TypeLine: "Enchantment",
	}
	d8743Spirit = effects.ReturnThisAs{
		As:       game.EntersAs{AddTypes: []string{"Creature"}, CreatureTypes: []string{"Spirit"}, Label: "Conformance — it's a Spirit"},
		TypeLine: "Creature — Spirit", Counter: game.CounterCharge, N: 4,
	}
)

func init() {
	for name, c := range map[string]conformanceCase{
		"PutThisOnBottomOfLibrary":  {step: effects.PutThisOnBottomOfLibrary{}, stamped: true, diedSource: true},
		"ReturnThisAs:enchantment":  {step: d8743Enchantment, stamped: true, diedSource: true},
		"ReturnThisAs:counters":     {step: d8743Spirit, stamped: true, diedSource: true},
		"ReturnTheDeadCardFaceDown": {step: effects.ReturnTheDeadCardFaceDown{}, stamped: true, diedSource: true},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// d8743Refusal is a step read for an item of a creature that died, on a
// board where change says what is different about its card.
type d8743Refusal struct {
	step    effects.Applier
	change  func(g *game.Game, me *game.Player, dead *game.Card)
	item    func(item *game.StackItem)
	refuses bool
}

func d8743Refusals(t *testing.T, cases map[string]d8743Refusal) {
	t.Helper()
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushVanillaCreature(g, me.ID, "Conformance Dead", 3, 3)
			source := effectstest.CardByID(g, src)
			item := game.NewTriggeredItem(&source, "Footprint refusal probe")
			item.ID = uuid.New()
			item.SourceObject = game.ObjectRef{ID: src, Epoch: source.ObjectEpoch}
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(src); err != nil {
					t.Fatal(err)
				}
			})
			item.Trigger = &game.TriggerContext{
				Event:  game.Event{Kind: game.EventLTB, CardID: src, LastKnownController: me.ID, LastKnownTypes: []string{"Creature"}},
				Object: &game.ObjectSnapshot{ID: src, Epoch: source.ObjectEpoch},
			}
			if c.item != nil {
				c.item(item)
			}
			steps, ok := effects.StepFootprints(c.step)
			if !ok {
				t.Fatal("the step declares no footprint")
			}
			g.WithWriteLock(func() {
				for i := range me.Graveyard.Cards {
					if me.Graveyard.Cards[i].InstanceID == src && c.change != nil {
						c.change(g, me, &me.Graveyard.Cards[i])
					}
				}
			})
			g.ReadSnapshot(func() {})
			g.WithWriteLock(func() { _, ok = footprintDeclarationOfSteps(g, item, steps) })
			if ok == c.refuses {
				t.Errorf("described %v, want %v", ok, !c.refuses)
			}
		})
	}
}

func d8743Commander(_ *game.Game, _ *game.Player, dead *game.Card) { dead.IsCommander = true }

func d8743Melded(_ *game.Game, _ *game.Player, dead *game.Card) {
	dead.SplitSiblings = []game.ObjectRef{{ID: uuid.New()}}
}

func d8743NoObject(item *game.StackItem) { item.SourceObject = game.ObjectRef{} }

func d8743NoEvent(item *game.StackItem) { item.Trigger = nil }

func d8743Finks(_ *game.Game, _ *game.Player, dead *game.Card) {
	dead.OracleID = "5470dcfa-4eff-43da-abf7-19922841f719"
}

// The items and cards one of the graveyard moves isn't what its declaration
// says for, so the check refuses it and the batch asks.
func TestOwnMoveStepsRefuseWhatTheyDontDescribe(t *testing.T) {
	bottom, faceDown := effects.PutThisOnBottomOfLibrary{}, effects.ReturnTheDeadCardFaceDown{}
	d8743Refusals(t, map[string]d8743Refusal{
		"the bottom of the library":                   {step: bottom},
		"the bottom, a commander":                     {step: bottom, change: d8743Commander, refuses: true},
		"the bottom, a melded permanent's card":       {step: bottom, change: d8743Melded, refuses: true},
		"the bottom, an item that names no object":    {step: bottom, item: d8743NoObject, refuses: true},
		"back as an enchantment":                      {step: d8743Enchantment},
		"back as an enchantment, a commander":         {step: d8743Enchantment, change: d8743Commander},
		"back as an enchantment, a melded card":       {step: d8743Enchantment, change: d8743Melded, refuses: true},
		"back as an enchantment, no object":           {step: d8743Enchantment, item: d8743NoObject, refuses: true},
		"back as an enchantment, an entry trigger":    {step: d8743Enchantment, change: d8743Finks},
		"back with counters":                          {step: d8743Spirit},
		"face down":                                   {step: faceDown},
		"face down, a card with an entry trigger":     {step: faceDown, change: d8743Finks},
		"face down, a melded permanent's card":        {step: faceDown, change: d8743Melded, refuses: true},
		"face down, an item with no triggering death": {step: faceDown, item: d8743NoEvent, refuses: true},
	})
}
