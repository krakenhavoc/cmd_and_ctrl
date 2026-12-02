package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f026Box    = "017f1f83-18a8-4523-917d-98f6ca7838b7"
	f026Doom   = "7db538a8-30ed-49d6-9104-d522da8f87ea"
	f026Toothy = "72bc92c8-634c-4749-9cee-50e683e1247a"
	f026Slaw   = "d563d988-7a6e-4870-a20a-02c7b8f0f879"
)

func TestF026CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f026Box: "Box of Free-Range Goblins", f026Doom: "Chittering Doom",
		f026Toothy: "Toothy and Zndrsplt", f026Slaw: "Simic Slaw",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f026LastRoll(t *testing.T, g *game.Game, from int) game.Event {
	t.Helper()
	var last game.Event
	n := 0
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventRollDie {
			last = ev
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d dice rolled, want one", n)
	}
	return last
}

func f026Goblins(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if effects.IsToken(c) && c.Name == name {
			n++
		}
	}
	return n
}

func f026RollDice(t *testing.T, g *game.Game, source game.Card, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		item := &game.StackItem{SourceCardID: source.InstanceID, Controller: source.Controller}
		if err := (effects.RollDice{Sides: 6, N: n}).Apply(effects.NewContext(g, item)); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestBoxOfFreeRangeGoblinsMakesAsManyGoblinsAsTheRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	from := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Box of Free-Range Goblins", "Sorcery", f026Box, nil)
	effectstest.PassPriorityAroundTable(t, g)
	roll := f026LastRoll(t, g, from)
	if roll.Sides != 6 {
		t.Errorf("rolled a d%d", roll.Sides)
	}
	if got := f026Goblins(g, "Goblin"); got != roll.Amount {
		t.Errorf("%d Goblins, want %d", got, roll.Amount)
	}
}

func TestChitteringDoomMakesASquirrelForEachDieOfFourOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	doom := effectstest.B12Push(g, me.ID, "Chittering Doom", "Enchantment", f026Doom, 0, 0)
	src, _ := g.LookupCardForEffect(doom)
	from := len(g.Events)
	f026RollDice(t, g, src, 5)
	want := 0
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventRollDie && ev.Amount >= 4 {
			want++
		}
	}
	if got := f026Goblins(g, "Squirrel"); got != want {
		t.Errorf("%d Squirrels for dice %v, want %d", got, effectstest.RandomEvents(g, game.EventRollDie), want)
	}
	// An opponent's dice are not yours.
	before := f026Goblins(g, "Squirrel")
	opp := effectstest.OpponentOf(g)
	g.WithWriteLock(func() {
		item := &game.StackItem{SourceCardID: doom, Controller: opp.ID}
		if err := (effects.RollDice{Sides: 6, N: 5}).Apply(effects.NewContext(g, item)); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := f026Goblins(g, "Squirrel"); got != before {
		t.Errorf("an opponent's dice made %d Squirrels", got-before)
	}
}

func TestToothyAndZndrspltGrowsOnWonFlipsAndDrawsItsCountersWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	id := effectstest.B12Push(g, me.ID, "Toothy and Zndrsplt", "Legendary Creature — Homunculus Illusion", f026Toothy, 2, 2)
	effectstest.EmitCoinFlip(g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EmitCoinFlip(g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EmitCoinFlip(g, me.ID, false)
	effectstest.EmitCoinFlip(g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 2 {
		t.Fatalf("%d counters after two of my won flips (a lost flip and an opponent's win count for nothing), want 2", n)
	}
	hand := len(me.Hand.Cards)
	effectstest.B18Kill(t, g, id)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d on leaving, want 2", got)
	}
}

func TestToothyAndZndrspltFlipsUntilYouLoseAtBeginningOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Toothy and Zndrsplt", "Legendary Creature — Homunculus Illusion", f026Toothy, 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	call := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
	if call == nil || call.Chooser != me.ID {
		t.Fatal("no coin call for the controller at the beginning of combat")
	}
}

func TestSimicSlawCountsDeathBatchesAndSacrificesForCardsAndLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	slaw := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Simic Slaw", "Artifact — Food Clue", f026Slaw)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 1, 1)
	b := effectstest.PushVanillaCreature(g, opp.ID, "B", 1, 1)
	c := effectstest.PushVanillaCreature(g, opp.ID, "C", 1, 1)
	effectstest.B18Kill(t, g, a)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B18Kill(t, g, b)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B18Kill(t, g, c)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, slaw, game.CounterCharge); n != 3 {
		t.Fatalf("%d charge counters after three deaths, want 3", n)
	}
	life, hand := me.Life, len(me.Hand.Cards)
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	if err := g.ActivateCatalogAbility(me.ID, slaw, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(slaw) {
		t.Error("Simic Slaw was not sacrificed")
	}
	if me.Life != life+3 || len(me.Hand.Cards) != hand+3 {
		t.Errorf("life %d->%d, hand %d->%d; want +3 each", life, me.Life, hand, len(me.Hand.Cards))
	}
}
