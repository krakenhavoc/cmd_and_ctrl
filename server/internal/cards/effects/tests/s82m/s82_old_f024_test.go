package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f024 (#6479): Circuits Act, Clowning Around, Dissatisfied
// Customer, Monoxa, Non-Human Cannonball, Pair o' Dice Lost, Resolute
// Veggiesaur.

const (
	f024Circuits   = "14421f6a-2cd6-4438-9ac9-dc06d2c7befb"
	f024Clowning   = "9ae778b4-f8dd-4dec-b949-5b8c29120512"
	f024Customer   = "15cea1c7-2c11-4e33-9b71-9ed94091bcac"
	f024Monoxa     = "d8e6cdab-234a-46b9-8b6c-164034cf2bc7"
	f024Cannonball = "d4f3d013-d9e3-47bc-a615-b25f2c932b7c"
	f024Veggie     = "9b0607d6-1f24-441f-b310-aa2c148726a7"
	f024Pair       = "6562ab6b-6f18-42fd-9365-f058a71465cc"
)

func TestF024CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f024Circuits: "Circuits Act", f024Clowning: "Clowning Around", f024Customer: "Dissatisfied Customer",
		f024Monoxa: "Monoxa, Midway Manager", f024Cannonball: "Non-Human Cannonball",
		f024Veggie: "Resolute Veggiesaur", f024Pair: "Pair o' Dice Lost",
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

func f024Rolls(g *game.Game, from int) (out []game.Event) {
	g.WithWriteLock(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

func f024Robots(g *game.Game, owner uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Clown Robot" && c.Controller == owner {
			n++
		}
	}
	return n
}

// Circuits Act: a Clown Robot for each different result of three dice.
func TestCircuitsActMakesARobotPerDifferentResult(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 40 && len(seen) < 3; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Circuits Act", "Sorcery", f024Circuits, nil)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f024Rolls(g, from)
		if len(rolls) != 3 {
			t.Fatalf("rolled %v, want three d6", rolls)
		}
		distinct := map[int]bool{}
		for _, r := range rolls {
			if r.Sides != 6 {
				t.Fatalf("a d%d", r.Sides)
			}
			distinct[r.Amount] = true
		}
		seen[len(distinct)] = true
		if n := f024Robots(g, me.ID); n != len(distinct) {
			t.Errorf("%d Robots for %d different results", n, len(distinct))
		}
	}
	if len(seen) < 2 {
		t.Fatalf("only saw %v different-result counts", seen)
	}
}

// Clowning Around: two Robots, then a third when the die is at most the
// number of Robots you control.
func TestClowningAroundAddsAThirdRobotOnALowRoll(t *testing.T) {
	seenLow, seenHigh := false, false
	for i := 0; i < 40 && !(seenLow && seenHigh); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Clowning Around", "Sorcery", f024Clowning, nil)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f024Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		want := 2
		if rolls[0].Amount <= 2 {
			want = 3
			seenLow = true
		} else {
			seenHigh = true
		}
		if n := f024Robots(g, me.ID); n != want {
			t.Errorf("rolled %d: %d Robots, want %d", rolls[0].Amount, n, want)
		}
	}
	if !seenLow || !seenHigh {
		t.Fatalf("low=%v high=%v", seenLow, seenHigh)
	}
}

// Dissatisfied Customer: lose that much life on a 3 or less.
func TestDissatisfiedCustomerLosesLifeOnALowRoll(t *testing.T) {
	seenLow, seenHigh := false, false
	for i := 0; i < 40 && !(seenLow && seenHigh); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		life := me.Life
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Dissatisfied Customer", "Creature — Vampire Guest", f024Customer, nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f024Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		want := life
		if r := rolls[0].Amount; r <= 3 {
			want = life - r
			seenLow = true
		} else {
			seenHigh = true
		}
		if me.Life != want {
			t.Errorf("rolled %d: life %d, want %d", rolls[0].Amount, me.Life, want)
		}
	}
	if !seenLow || !seenHigh {
		t.Fatalf("low=%v high=%v", seenLow, seenHigh)
	}
}

// Monoxa: first strike on a 3+, menace on a 4+, lifelink on a 5+, and the
// {6} ability rolls.
func TestMonoxaGainsAbilitiesOnHighRolls(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 200 && len(seen) < 6; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		m := effectstest.B12Push(g, me.ID, "Monoxa, Midway Manager", "Legendary Creature — Vampire Employee", f024Monoxa, 3, 3)
		from := len(g.Events)
		if err := g.ActivateCatalogAbility(me.ID, m, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f024Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		r := rolls[0].Amount
		seen[r] = true
		for kw, min := range map[string]int{"first strike": 3, "menace": 4, "lifelink": 5} {
			if got := effectstest.HasEffectiveKeyword(t, g, m, kw); got != (r >= min) {
				t.Errorf("rolled %d: %s=%v", r, kw, got)
			}
		}
	}
	if len(seen) < 6 {
		t.Fatalf("only saw %v", seen)
	}
}

// Non-Human Cannonball: when it dies, a die; 4 or less is that much
// damage to you.
func TestNonHumanCannonballDamagesYouOnALowRoll(t *testing.T) {
	seenLow, seenHigh := false, false
	for i := 0; i < 40 && !(seenLow && seenHigh); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		c := effectstest.B12Push(g, me.ID, "Non-Human Cannonball", "Artifact Creature — Clown Robot", f024Cannonball, 4, 3)
		life := me.Life
		from := len(g.Events)
		effectstest.KillCreature(t, g, me.ID, c)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f024Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		want := life
		if r := rolls[0].Amount; r <= 4 {
			want = life - r
			seenLow = true
		} else {
			seenHigh = true
		}
		if me.Life != want {
			t.Errorf("rolled %d: life %d, want %d", rolls[0].Amount, me.Life, want)
		}
	}
	if !seenLow || !seenHigh {
		t.Fatalf("low=%v high=%v", seenLow, seenHigh)
	}
}

// Resolute Veggiesaur: only the third die you roll each turn counts, and
// only yours.
func TestResoluteVeggiesaurCountsTheThirdDie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	v := effectstest.B12Push(g, me.ID, "Resolute Veggiesaur", "Creature — Dinosaur Employee", f024Veggie, 3, 3)
	roll := func(who *game.Player) {
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(game.DiceRoll{Player: who.ID, Source: v, Sides: 6, N: 1}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	roll(opp) // not mine
	roll(me)
	roll(me)
	if n := effectstest.CounterCount(g, v, game.CounterPlusOne); n != 0 {
		t.Fatalf("%d counters after two of my dice", n)
	}
	roll(me)
	if n := effectstest.CounterCount(g, v, game.CounterPlusOne); n != 1 {
		t.Fatalf("%d counters after my third die, want 1", n)
	}
	roll(me)
	roll(me)
	if n := effectstest.CounterCount(g, v, game.CounterPlusOne); n != 1 {
		t.Fatalf("%d counters after five dice, want 1", n)
	}
}

// Pair o' Dice Lost: return cards with total mana value X or less from your
// graveyard; the spell is exiled.
func TestPairODiceLostReturnsCardsUpToTheTotal(t *testing.T) {
	for i := 0; i < 8; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		var ids []uuid.UUID
		for _, mv := range []string{"{1}", "{2}", "{3}", "{4}", "{9}{9}", "{9}{9}{1}"} {
			id := uuid.New()
			ids = append(ids, id)
			me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Gy " + mv, TypeLine: "Sorcery", ManaCost: mv, Owner: me.ID, Controller: me.ID})
		}
		from := len(g.Events)
		pair := effectstest.CastCatalogSpell(t, g, "Pair o' Dice Lost", "Instant", f024Pair, nil)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f024Rolls(g, from)
		if len(rolls) != 2 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want two d6", rolls)
		}
		x := rolls[0].Amount + rolls[1].Amount
		if !effectstest.InExile(g, pair) && me.Graveyard.Contains(pair) {
			t.Error("Pair o' Dice Lost went to the graveyard instead of exile")
		}
		p := effectstest.ChooseCardsChoiceFor(g, me.ID)
		if p == nil {
			t.Fatalf("no prompt for a total of %d", x)
		}
		offered := map[uuid.UUID]bool{}
		for _, id := range p.ChooseCards {
			offered[id] = true
		}
		if offered[ids[4]] || offered[ids[5]] || offered[pair] {
			t.Errorf("total %d offered a over-12 card or the spell: %v", x, p.ChooseCards)
		}
		// everything offered that is worth at most X, all together, when it fits;
		// otherwise a set that is too large is refused
		all := []uuid.UUID{ids[0], ids[1], ids[2], ids[3]}
		var fit []uuid.UUID
		total := 0
		for k, id := range all {
			if total+k+1 <= x {
				fit = append(fit, id)
				total += k + 1
			}
		}
		if total < 10 {
			if err := g.ResolveChooseCards(p.ID, me.ID, all); err == nil && x < 10 {
				t.Fatalf("a set worth 10 was accepted for a total of %d", x)
			}
		}
		effectstest.AnswerChooseCards(t, g, me.ID, fit...)
		for _, id := range fit {
			if !effectstest.HandHasID(me, id) {
				t.Errorf("a chosen card did not return to hand (total %d)", x)
			}
		}
		for _, id := range all {
			inFit := false
			for _, f := range fit {
				inFit = inFit || f == id
			}
			if !inFit && !me.Graveyard.Contains(id) {
				t.Errorf("an unchosen card left the graveyard")
			}
		}
	}
}
