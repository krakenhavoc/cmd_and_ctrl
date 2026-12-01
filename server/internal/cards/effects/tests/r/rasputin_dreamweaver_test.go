package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rasputin_dreamweaver_test.go — Rasputin Dreamweaver (S82 #5639, seam
// counter-cap-and-turn-start-untapped): every test plays the real catalog
// entry through the engine.

const rasputinOracle = "fef452ee-9018-4175-bb79-476544e48433"

func TestRasputinDreamweaverIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(rasputinOracle)
	if !ok {
		t.Fatal("Rasputin Dreamweaver is not registered")
	}
	if spec.Name != "Rasputin Dreamweaver" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// rasputinEnter puts Rasputin onto the battlefield from the hand, so its
// entry replacement applies.
func rasputinEnter(t *testing.T, g *game.Game, owner *game.Player) uuid.UUID {
	t.Helper()
	c := game.NewCard("Rasputin Dreamweaver", owner.ID)
	c.TypeLine, c.OracleID, c.Power, c.Toughness = "Legendary Creature — Human Wizard", rasputinOracle, 4, 1
	owner.Hand.PushTop(c)
	var id uuid.UUID
	g.WithWriteLock(func() {
		var err error
		id, err = g.PutFromHandOntoBattlefieldForEffect(c.InstanceID, game.HandEntryOptions{Controller: owner.ID})
		if err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, id).SummonedThisTurn = false })
	return id
}

func rasputinDreams(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.LayeredCard(t, g, id).Counters["dream"]
}

func rasputinSetDreams(g *game.Game, id uuid.UUID, n int) {
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardByID(g, id)
		if c.Counters == nil {
			c.Counters = map[string]int{}
		}
		c.Counters["dream"] = n
	})
}

func TestRasputinDreamweaverEntersWithSevenAndMakesColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := rasputinEnter(t, g, me)
	if got := rasputinDreams(t, g, r); got != 7 {
		t.Fatalf("entered with %d dream counters, want 7", got)
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, r, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("remove a dream counter for {C}: %v", err)
	}
	if got := rasputinDreams(t, g, r); got != 6 {
		t.Errorf("%d dream counters after the mana ability, want 6", got)
	}
	if got := me.ManaPool.Total(); got != 1 {
		t.Errorf("mana in the pool %d, want 1", got)
	}
	if effectstest.B16Tapped(t, g, r) {
		t.Error("the mana ability tapped Rasputin; its cost is the counter alone")
	}
}

func TestRasputinDreamweaverCannotPayWithNoDreamCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := rasputinEnter(t, g, me)
	effectstest.AdvanceToMain(t, g)
	rasputinSetDreams(g, r, 0)
	if err := g.ActivateManaAbility(me.ID, r, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("the mana ability was paid with no dream counter")
	}
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the prevention ability was paid with no dream counter")
	}
	if got := me.ManaPool.Total(); got != 0 {
		t.Errorf("mana in the pool %d, want 0", got)
	}
}

func TestRasputinDreamweaverPreventsTheNextDamageToItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := rasputinEnter(t, g, me)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, r, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("remove a dream counter to prevent: %v", err)
	}
	if got := rasputinDreams(t, g, r); got != 6 {
		t.Errorf("%d dream counters after the cost, want 6 (paid on activation)", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.New(), r, 1); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(r) {
		t.Fatal("1 damage to the 4/1 was not prevented")
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.New(), r, 1); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(r) {
		t.Error("the shield prevented more than the next 1 damage")
	}
}

// TestRasputinDreamweaverGetsACounterIfItStartedTheTurnUntapped pins the
// upkeep ability's intervening "if" (CR 603.4) against the turn-start
// stamp: untapped as the turn began gets a counter, tapped as it began (and
// untapped by the untap step) gets none.
func TestRasputinDreamweaverGetsACounterIfItStartedTheTurnUntapped(t *testing.T) {
	for _, tapped := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		r := rasputinEnter(t, g, me)
		effectstest.AdvanceToMain(t, g)
		rasputinSetDreams(g, r, 4)
		if tapped {
			g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, r).Tapped = true })
		}
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.B16Tapped(t, g, r) {
			t.Fatal("Rasputin did not untap in the untap step")
		}
		want := 5
		if tapped {
			want = 4
		}
		if got := rasputinDreams(t, g, r); got != want {
			t.Errorf("tapped as the turn began=%v: %d dream counters after the upkeep, want %d", tapped, got, want)
		}
	}
}

// TestRasputinDreamweaverCannotHaveMoreThanSeven pins CR 704.5r: a counter
// put on past seven is put on, and the state-based action takes it off.
func TestRasputinDreamweaverCannotHaveMoreThanSeven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	r := rasputinEnter(t, g, me)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(r, "dream", 3); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if got := rasputinDreams(t, g, r); got != 7 {
		t.Errorf("%d dream counters after three more and a state check, want 7", got)
	}
	// The upkeep counter at seven is removed again by the next check.
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if got := rasputinDreams(t, g, r); got != 7 {
		t.Errorf("%d dream counters after the upkeep at the cap, want 7", got)
	}
	// Other counter kinds are not capped.
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(r, game.CounterPlusOne, 9); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if got := effectstest.LayeredCard(t, g, r).Counters[game.CounterPlusOne]; got != 9 {
		t.Errorf("%d +1/+1 counters, want 9 (only dream counters are capped)", got)
	}
}
