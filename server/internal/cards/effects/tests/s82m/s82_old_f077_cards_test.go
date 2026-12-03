package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f077_cards_test.go — gap7 batch f077 (S82, #6479), Unknown Event
// cards. Each test plays the real catalog entry.

const (
	f077Seraph   = "357f32bb-b33d-4903-9113-fa9048b1a822"
	f077Cactus   = "ab9cba15-4393-4cc5-8324-dae98a9e7642"
	f077Toeclaws = "4adff50b-4e7f-430d-a0b3-068e1387ae27"
)

func f077Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF077SixthSeraphOffersDemonstrateOnArtifactSpellsOnly(t *testing.T) {
	f077Full(t, f077Seraph, "The Sixth Seraph")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	seraph := effectstest.PushCatalogPermanent(g, me.ID, "The Sixth Seraph", "Legendary Creature — Angel", f077Seraph, false)
	if !effectstest.HasKeywordOf(g, seraph, "flying") {
		t.Error("The Sixth Seraph lacks flying")
	}
	effectstest.CastCatalogSpell(t, g, "Widget", "Artifact", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.AwaitTriggerPrompt(t, g, me.ID)
	if c == nil {
		t.Fatal("no demonstrate prompt for an artifact spell")
	}
	if err := g.ResolveTriggerPrompt(c.ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Bear Cub", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestTriggerPrompt(g, me.ID); c != nil {
		t.Fatal("a creature spell was offered demonstrate")
	}
}

func TestF077SpikeCactusEntersWithACounterPerManaSpentAndSpreadsThem(t *testing.T) {
	f077Full(t, f077Cactus, "The Spike Cactus")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FloatMana(t, g, me, "{G}{G}{G}")
	cardID := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: cardID, Name: "The Spike Cactus", TypeLine: "Legendary Creature — Spike", OracleID: f077Cactus, ManaCost: "{1}{G}{G}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, cardID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the Cactus: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var cactus uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.OracleID == f077Cactus {
				cactus = c.InstanceID
			}
		}
	})
	if cactus == uuid.Nil {
		t.Fatal("the Cactus did not enter")
	}
	if n := effectstest.CountersOn(g, cactus, game.CounterPlusOne); n != 3 {
		t.Fatalf("%d counters, want 3 (mana spent)", n)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, cactus, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if n := effectstest.CountersOn(g, cactus, game.CounterPlusOne); n != 2 {
		t.Errorf("the cost left %d counters on the Cactus, want 2", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("%d counters on the Bear, want 1", n)
	}
}

func TestF077RoaringToeclawsDoublesBigCreaturesWhenTheyUntap(t *testing.T) {
	f077Full(t, f077Toeclaws, "The Roaring Toeclaws")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	toe := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "The Roaring Toeclaws", TypeLine: "Legendary Creature — Dinosaur", OracleID: f077Toeclaws, ManaCost: "{3}{G}{G}", Power: 5, Toughness: 5})
	big := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Big Guy", TypeLine: "Creature — Giant", ManaCost: "{4}{G}", Power: 3, Toughness: 3})
	small := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Small Guy", TypeLine: "Creature — Giant", ManaCost: "{2}{G}", Power: 3, Toughness: 3})
	theirs := effectstest.M3cb1Push(g, g.Seats[1].ID, game.Card{Name: "Their Big", TypeLine: "Creature — Giant", ManaCost: "{4}{G}", Power: 3, Toughness: 3})
	effectstest.TapForTest(t, g, toe, big, small, theirs)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, toe, game.CounterPlusOne); n != 5 {
		t.Errorf("the Toeclaws has %d counters, want 5 (its power)", n)
	}
	if n := effectstest.CountersOn(g, big, game.CounterPlusOne); n != 3 {
		t.Errorf("the other big creature has %d counters, want 3 (its power)", n)
	}
	if n := effectstest.CountersOn(g, small, game.CounterPlusOne); n != 0 {
		t.Errorf("a mana value 3 creature got %d counters", n)
	}
	if n := effectstest.CountersOn(g, theirs, game.CounterPlusOne); n != 0 {
		t.Errorf("an opponent's creature got %d counters", n)
	}
}

const f077Gravymaker = "95a3b0ec-02b8-4615-ac2f-54f967043474"

func TestF077GravymakerMarksOnePermanentPerPlayerAndRadsTheirControllerOnDeath(t *testing.T) {
	f077Full(t, f077Gravymaker, "The Radioactive Gravymaker")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	land := effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false)
	effectstest.TrekB31Enter(t, g, me, game.Card{Name: "The Radioactive Gravymaker", TypeLine: "Legendary Creature — Human Bard", OracleID: f077Gravymaker, ManaCost: "{2}{B}{G}", Power: 3, Toughness: 2})
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("no target prompt")
	}
	if effectstest.HasID(prompt.PickTargetCards, land) {
		t.Error("a land was offered")
	}
	effectstest.PickCard(t, g, me.ID, mine)
	effectstest.PickCard(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	// Proliferate: choose both marked permanents.
	if effectstest.ProliferatePrompt(g) == nil {
		t.Fatal("no proliferate prompt after the counters")
	}
	effectstest.AnswerProliferate(t, g, mine, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, mine, "gravy"); n != 2 {
		t.Errorf("my Bear has %d gravy counters, want 2", n)
	}
	if n := effectstest.CountersOn(g, theirs, "gravy"); n != 2 {
		t.Errorf("their Bear has %d gravy counters, want 2", n)
	}
	// Their Bear dies: its controller gets a rad counter for each gravy counter.
	effectstest.KillCreature(t, g, opp.ID, theirs)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.RadOf(opp); got != 2 {
		t.Errorf("the opponent has %d rad counters, want 2", got)
	}
	if got := effectstest.RadOf(me); got != 0 {
		t.Errorf("I have %d rad counters, want 0", got)
	}
}
