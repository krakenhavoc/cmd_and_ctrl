package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f028Scheme  = "07e7bcff-f95b-4b02-9827-86ee319be5b8"
	f028Steel   = "91207a94-640b-4e3e-a459-6d097e66418d"
	f028Subject = "a1630207-a661-40c4-8164-367a24dd92f0"
)

func TestF028CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f028Scheme: "Squirrel-Powered Scheme", f028Steel: "Steel Squirrel", f028Subject: "Willing Test Subject",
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

func f028Roll(t *testing.T, g *game.Game, roller, source game.Card, n int) []game.Event {
	t.Helper()
	from := len(g.Events)
	g.WithWriteLock(func() {
		item := &game.StackItem{SourceCardID: source.InstanceID, Controller: roller.Controller}
		if err := (effects.RollDice{Sides: 6, N: n}).Apply(effects.NewContext(g, item)); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	var out []game.Event
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventRollDie {
			out = append(out, ev)
		}
	}
	return out
}

// "Increase the result of each die you roll by 2." The natural result stays
// on the die; the modifier beside it is the increase; an opponent's dice are
// not yours.
func TestSquirrelPoweredSchemeIncreasesEachOfYourDiceByTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	scheme := effectstest.SeedPermanent(g, me.ID, "Squirrel-Powered Scheme", "Enchantment")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == scheme {
				g.Battlefield.Cards[i].OracleID = f028Scheme
			}
		}
	})
	src, _ := g.LookupCardForEffect(scheme)
	mine := f028Roll(t, g, src, src, 4)
	if len(mine) != 4 {
		t.Fatalf("rolled %d dice, want 4", len(mine))
	}
	for _, ev := range mine {
		if ev.Modifier != 2 || ev.RollResult() != ev.Amount+2 || ev.Amount < 1 || ev.Amount > 6 {
			t.Errorf("die: natural %d, modifier %d", ev.Amount, ev.Modifier)
		}
	}
	oppSrc := src
	oppSrc.Controller = opp.ID
	for _, ev := range f028Roll(t, g, oppSrc, src, 4) {
		if ev.Modifier != 0 {
			t.Errorf("an opponent's die was increased by %d", ev.Modifier)
		}
	}
}

// With the Scheme, results of 3 and 4 now count as 5 and 6: a natural 3 on a
// die triggers "5 or higher". The Squirrel's pump is each such die's result.
func TestSteelSquirrelPumpsByEachDieOfFiveOrMoreAndRollsForSix(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	squirrel := effectstest.B12Push(g, me.ID, "Steel Squirrel", "Artifact Creature — Squirrel", f028Steel, 1, 1)
	src, _ := g.LookupCardForEffect(squirrel)
	dice := f028Roll(t, g, src, src, 5)
	want := 1
	for _, ev := range dice {
		if ev.RollResult() >= 5 {
			want += ev.RollResult()
		}
	}
	if p, tough := effectstest.B38PT(t, g, squirrel); p != want || tough != want {
		t.Errorf("%d/%d after dice %v, want %d/%d", p, tough, dice, want, want)
	}
	// {6}: Roll a six-sided die.
	for i := 0; i < 6; i++ {
		me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	}
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, squirrel, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventRollDie {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the {6} ability rolled %d dice, want 1", n)
	}
}

func TestWillingTestSubjectGrowsForEachDieOfFourOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	subject := effectstest.B12Push(g, me.ID, "Willing Test Subject", "Creature — Spider Monkey Scientist", f028Subject, 2, 2)
	src, _ := g.LookupCardForEffect(subject)
	dice := f028Roll(t, g, src, src, 5)
	want := 0
	for _, ev := range dice {
		if ev.RollResult() >= 4 {
			want++
		}
	}
	if n := effectstest.CounterCount(g, subject, game.CounterPlusOne); n != want {
		t.Errorf("%d counters for dice %v, want %d", n, dice, want)
	}
}

// With a Scheme on the table, Willing Test Subject's "4 or higher" is read on
// the increased result, so a natural 2 grows it.
func TestWillingTestSubjectReadsTheIncreasedResult(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Squirrel-Powered Scheme", "Enchantment", f028Scheme, 0, 0)
	subject := effectstest.B12Push(g, me.ID, "Willing Test Subject", "Creature — Spider Monkey Scientist", f028Subject, 2, 2)
	src, _ := g.LookupCardForEffect(subject)
	dice := f028Roll(t, g, src, src, 4)
	want := 0
	for _, ev := range dice {
		if ev.Amount+2 >= 4 {
			want++
		}
	}
	if n := effectstest.CounterCount(g, subject, game.CounterPlusOne); n != want {
		t.Errorf("%d counters for dice %v with the Scheme, want %d", n, dice, want)
	}
}
