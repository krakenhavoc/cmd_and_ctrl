package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_jyoti_9903_test.go — #9903 (bot291, seed 91204
// t10): Jyoti, Moag Ancient's "At the beginning of combat on your turn,
// land creatures you control get +X/+X until end of turn, where X is
// Jyoti's power" was a closure, so beside Desert Warfare's Sand Warriors,
// which aren't lands, the batch asked "The game can't yet compare Jyoti's
// trigger with the others". It now declares a pump of the land creatures
// you control, sized by Jyoti's power: a land entering joins the set, and
// a change to Jyoti's power changes X, so either still asks.

const t9903Jyoti = "67f0cef6-8ef4-4c39-b306-2b580036894e"

func TestJyotiDeclaresAPumpOfItsLandCreatures(t *testing.T) {
	found := false
	for _, r := range game.CatalogTriggers(t9903Jyoti) {
		for _, s := range r.Footprint {
			if s.Kind == game.FootprintPumpEachCreature && s.LandCreatures && s.AmountFromSourcePower {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no Jyoti row declares a land-creature pump sized by its power")
	}
}

// t9903JyotiCombat puts Jyoti (4/4), a 1/1 Forest Dryad land creature and
// the named permanents on my side, goes to my beginning of combat, and
// settles the stack, answering any target pick with pick. It returns the
// first order prompt, Jyoti and the Dryad.
func t9903JyotiCombat(t *testing.T, pick uuid.UUID, cards ...[2]string) (*game.PendingChoice, *game.Game, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	jyoti := effectstest.B43Catalog(g, me.ID, "Jyoti, Moag Ancient", "Legendary Creature — Elemental", t9903Jyoti, 4, 4)
	dryad := effectstest.B12Creature(g, me.ID, "Forest Dryad", "Land Creature — Forest Dryad", 1, 1)
	for _, c := range cards {
		pushUpkeepCard(t, g, me, c[0], c[1])
	}
	if pick == uuid.Nil {
		pick = jyoti
	}
	effectstest.AdvanceToStepOf(t, g, 0, game.StepBeginCombat)
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: pick}); err != nil {
					t.Fatalf("target: %v", err)
				}
			default:
				t.Fatalf("a %q prompt opened: %q", c.Kind, c.Reason)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first, g, jyoti, dryad
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil, nil, uuid.Nil, uuid.Nil
}

// Goblin Rabblemaster's Goblin is no land: it can't join Jyoti's set and
// changes nothing Jyoti's X reads, so the batch doesn't ask.
func TestJyotiBesideANonlandTokenMakerDoesNotAsk(t *testing.T) {
	first, g, jyoti, dryad := t9903JyotiCombat(t, uuid.Nil, [2]string{"Goblin Rabblemaster", "Creature — Goblin Warrior"})
	if first != nil {
		t.Fatalf("the batch asked: %q", first.TriggerOrderWhy)
	}
	if p := effectstest.EffectivePowerWithCounters(t, g, dryad); p != 5 {
		t.Errorf("the Dryad's power is %d, want 5 (1, +4)", p)
	}
	if p := effectstest.EffectivePowerWithCounters(t, g, jyoti); p != 4 {
		t.Errorf("Jyoti's power is %d, want 4: it is no land", p)
	}
}

// Zimone's +1/+1 counter on Jyoti changes X: resolved first the Dryad gets
// +5/+5, after it +4/+4. The batch still asks, and not because of Jyoti.
func TestJyotiBesideACounterOnItselfStillAsks(t *testing.T) {
	first, _, _, _ := t9903JyotiCombat(t, uuid.Nil, [2]string{"Zimone, Paradox Sculptor", "Legendary Creature — Human Wizard"})
	if first == nil {
		t.Fatal("Jyoti beside Zimone's counter on it did not ask")
	}
	if strings.Contains(first.TriggerOrderWhy, "can't yet compare Jyoti") {
		t.Errorf("asked because Jyoti is undescribed: %q", first.TriggerOrderWhy)
	}
}
