package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f025SixSidedDie     = "82185e99-903d-4b18-8ff9-fb4f95ff17fc"
	f025SlightMalfunc   = "d1f36c19-ef39-4204-b126-8ea051bde0d2"
	f025Hammer          = "4548d471-e78a-473e-84d4-cd2af64c9d28"
	f025Goblinson       = "63132b61-a684-4900-baf2-818904805208"
	f025VegAbomination  = "7f764d09-bfbf-4222-bd73-46d6cce8b470"
	f025ArtifactCreType = "Artifact Creature — Plant Mutant Food"
)

func TestF025CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f025SixSidedDie: "Six-Sided Die", f025SlightMalfunc: "Slight Malfunction", f025Hammer: "Strength-Testing Hammer",
		f025Goblinson: "The Space Family Goblinson", f025VegAbomination: "Vegetation Abomination",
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

func f025LastRoll(t *testing.T, g *game.Game, from int) game.Event {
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

// "{T}, Sacrifice this creature: Roll a six-sided die. You gain life equal
// to the result."
func TestVegetationAbominationSacrificesAndGainsLifeEqualToTheRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Vegetation Abomination", f025ArtifactCreType, f025VegAbomination, 2, 2)
	life := me.Life
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(id) {
		t.Error("the sacrifice is a cost: the creature should already be gone")
	}
	effectstest.PassPriorityAroundTable(t, g)
	roll := f025LastRoll(t, g, from)
	if roll.Sides != 6 {
		t.Errorf("rolled a d%d", roll.Sides)
	}
	if got := effectstest.LifeOf(g, me.ID); got != life+roll.Amount {
		t.Errorf("life %d, want %d + %d", got, life, roll.Amount)
	}
}

// Every face of the table, each cast against a fresh 9/9: the dice are the
// game's keyed stream, so the loop casts until it has seen all six.
func TestSixSidedDieTable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	seen := map[int]bool{}
	for i := 0; i < 200 && len(seen) < 6; i++ {
		victim := effectstest.B12Push(g, opp.ID, "Victim", "Creature", "", 9, 9)
		life := me.Life
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Six-Sided Die", "Instant", f025SixSidedDie,
			[]game.TargetRef{{Kind: game.TargetCard, ID: victim}})
		effectstest.PassPriorityAroundTable(t, g)
		roll := f025LastRoll(t, g, from).Amount
		seen[roll] = true
		p, tough := 0, 0
		if g.Battlefield.Contains(victim) {
			p, tough = effectstest.B38PT(t, g, victim)
		}
		switch roll {
		case 1:
			if tough != 1 {
				t.Errorf("roll 1: toughness %d, want base toughness 1", tough)
			}
		case 2:
			if n := effectstest.CounterCount(g, victim, game.CounterMinusOne); n != 2 {
				t.Errorf("roll 2: %d -1/-1 counters", n)
			}
		case 3:
			if me.Life != life+3 {
				t.Errorf("roll 3: life %d, want %d", me.Life, life+3)
			}
			if tough != 9 {
				t.Errorf("roll 3: toughness %d (damage is marked, not shrunk)", tough)
			}
		case 4:
			if p != 5 || tough != 5 {
				t.Errorf("roll 4: %d/%d, want 5/5", p, tough)
			}
		case 5:
			if g.Battlefield.Contains(victim) || !opp.Graveyard.Contains(victim) {
				t.Error("roll 5: the creature should be destroyed")
			}
		case 6:
			if g.Battlefield.Contains(victim) || opp.Graveyard.Contains(victim) || !g.Exile.Contains(victim) {
				t.Error("roll 6: the creature should be exiled")
			}
		}
		if roll != 3 && me.Life != life {
			t.Errorf("roll %d changed life %d -> %d", roll, life, me.Life)
		}
	}
	if len(seen) < 6 {
		t.Fatalf("only saw rolls %v", seen)
	}
}

// "Whenever equipped creature attacks, roll a six-sided die. That creature
// gets +X/+0 until end of turn ... Then if it has the greatest power or is
// tied for greatest power among creatures on the battlefield, draw a card."
func TestStrengthTestingHammerBoostsAndDrawsWhenGreatest(t *testing.T) {
	for _, bigOpponent := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
		hammer := effectstest.SeedEquipment(g, me.ID, "Strength-Testing Hammer", f025Hammer)
		effectstest.AttachForTest(t, g, hammer, bear)
		if bigOpponent {
			effectstest.B12Push(g, opp.ID, "Giant", "Creature — Giant", "", 20, 20)
		}
		hand := len(me.Hand.Cards)
		from := len(g.Events)
		effectstest.DeclareAttack(t, g, opp.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		x := f025LastRoll(t, g, from).Amount
		if p, _ := effectstest.B38PT(t, g, bear); p != 2+x {
			t.Errorf("bigOpponent=%v: power %d, want %d", bigOpponent, p, 2+x)
		}
		drew := len(me.Hand.Cards) - hand
		if want := 1; !bigOpponent && drew != want {
			t.Errorf("greatest power: drew %d, want %d", drew, want)
		}
		if bigOpponent && drew != 0 {
			t.Errorf("not the greatest power: drew %d", drew)
		}
	}
}

// "Whenever you roll a die, put a +1/+1 counter" (once per die), and trample
// "as long as you've rolled three or more dice this turn".
func TestSpaceFamilyGoblinsonCountersPerDieAndTramples(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "The Space Family Goblinson", "Legendary Creature — Goblin Guest", f025Goblinson, 1, 1)
	roll := func(n int) {
		g.WithWriteLock(func() {
			if err := (effects.RollDice{Sides: 6, N: n}).Apply(effects.NewContext(g, &game.StackItem{SourceCardID: id, Controller: me.ID})); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	roll(2)
	if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 2 {
		t.Errorf("two dice put %d counters, want 2", n)
	}
	if effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Error("trample after only two dice")
	}
	roll(1)
	if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 3 {
		t.Errorf("three dice put %d counters, want 3", n)
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Error("no trample after three dice this turn")
	}
}

var _ = uuid.Nil

// Bullet one: "Destroy target artifact."
func TestSlightMalfunctionDestroysAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := effectstest.OpponentOf(g)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock", "Artifact", "")
	effectstest.CastCatalogSpellWithModesTargets(t, g, f025SlightMalfunc, []int{0}, []game.TargetRef{{Kind: game.TargetCard, ID: rock}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact survived")
	}
}

// Bullet two: roll a die; "when you do" the trigger's up-to-X targets are
// chosen after the roll, and each takes 1 damage.
func TestSlightMalfunctionRollsThenDamagesUpToXChosenCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	var victims []uuid.UUID
	for i := 0; i < 8; i++ {
		victims = append(victims, effectstest.B12Push(g, opp.ID, "Victim", "Creature", "", 1, 9))
	}
	from := len(g.Events)
	effectstest.CastCatalogSpellWithModesTargets(t, g, f025SlightMalfunc, []int{1}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	x := f025LastRoll(t, g, from).Amount
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("the reflexive trigger asked for no targets")
	}
	var chosen []game.TargetRef
	for _, id := range victims[:x] {
		chosen = append(chosen, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, chosen); err != nil {
		t.Fatalf("choosing %d targets: %v", x, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i, id := range victims {
		want := 0
		if i < x {
			want = 1
		}
		got := -1
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				got = c.DamageMarked
			}
		}
		if got != want {
			t.Errorf("victim %d (X=%d): damage %d, want %d", i, x, got, want)
		}
	}
}
