package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// loyalty_as_mana_test.go — S82 GAP12 (#6479): loyalty spent as mana of
// any colour on cast_spell, Ashiok, Genderfear's grant. The card itself
// is pinned end to end in cards/effects.

// seedWalker puts a planeswalker with `loyalty` loyalty counters onto the
// battlefield under `controller`.
func seedWalker(g *Game, controller uuid.UUID, name string, loyalty int) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(Card{
		InstanceID: id,
		Name:       name,
		TypeLine:   "Legendary Planeswalker — Test",
		Owner:      controller,
		Controller: controller,
		Counters:   map[string]int{CounterLoyalty: loyalty},
	})
	return id
}

// loyaltyExile seeds an exiled card `owner` owns and grants `holder` the
// loyalty permission over it (grant false: a plain play permission).
func loyaltyExile(t *testing.T, g *Game, holder, owner uuid.UUID, cost string, grant bool) uuid.UUID {
	t.Helper()
	c := seedExile(g, owner, "Stolen Spell", "Instant", cost)
	g.WithWriteLock(func() {
		g.GrantCastPermissionToCardsForEffect(CastPermission{
			Player: holder, Zone: ZoneExile, LoyaltyAsAnyColor: grant,
			Duration: WhileInZoneDuration(), Label: "Test loyalty grant",
		}, []Card{c})
	})
	return c.InstanceID
}

// walkerLoyalty is the loyalty on a planeswalker still on the battlefield.
func walkerLoyalty(t *testing.T, g *Game, id uuid.UUID) int {
	t.Helper()
	var n int
	found := false
	g.WithWriteLock(func() {
		if c := g.findBattlefieldCardLocked(id); c != nil {
			n, found = c.Counters[CounterLoyalty], true
		}
	})
	if !found {
		t.Fatalf("planeswalker %v is not on the battlefield", id)
	}
	return n
}

// Loyalty pays the whole cost, coloured symbols included, with an empty
// pool under the strict gate, and comes off the walkers named, split as
// announced.
func TestLoyaltyPaysTheWholeCost(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	advanceTo(t, g, StepPrecombatMain)
	a := seedWalker(g, me.ID, "Walker A", 4)
	b := seedWalker(g, me.ID, "Walker B", 3)
	spell := loyaltyExile(t, g, me.ID, them.ID, "{1}{U}{B}", true)

	err := g.CastSpell(me.ID, spell, CastSpellParams{FromZone: "exile", Strict: true,
		LoyaltyPayments: []LoyaltyPayment{{PermanentID: a, Amount: 2}, {PermanentID: b, Amount: 1}}})
	if err != nil {
		t.Fatalf("cast paid with loyalty: %v", err)
	}
	if !onStack(g, spell) {
		t.Fatal("the spell is not on the stack")
	}
	if got := walkerLoyalty(t, g, a); got != 2 {
		t.Errorf("Walker A loyalty = %d, want 2", got)
	}
	if got := walkerLoyalty(t, g, b); got != 2 {
		t.Errorf("Walker B loyalty = %d, want 2", got)
	}
}

// Loyalty and mana pay one cost together, and the loyalty goes where the
// pool cannot pay: a {W}{U} spell with only {W} floating spends the one
// loyalty on {U}.
func TestLoyaltyPaysWhatThePoolCannot(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	advanceTo(t, g, StepPrecombatMain)
	a := seedWalker(g, me.ID, "Walker A", 4)
	spell := loyaltyExile(t, g, me.ID, them.ID, "{W}{U}", true)
	me.ManaPool.AddMana(ManaToken{Color: "W"})

	if err := g.CastSpell(me.ID, spell, CastSpellParams{FromZone: "exile", Strict: true,
		LoyaltyPayments: []LoyaltyPayment{{PermanentID: a, Amount: 1}}}); err != nil {
		t.Fatalf("mixed payment: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool left %d mana, want the {W} spent", me.ManaPool.Total())
	}
	if got := walkerLoyalty(t, g, a); got != 3 {
		t.Errorf("loyalty = %d, want 3", got)
	}
}

// With auto-tap, the split is the one the caster's lands can fund: a
// {G}{U} spell, one loyalty and a Forest.
func TestLoyaltyWithAutoTapFundsTheRest(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	advanceTo(t, g, StepPrecombatMain)
	a := seedWalker(g, me.ID, "Walker A", 2)
	forest := pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", "")
	spell := loyaltyExile(t, g, me.ID, them.ID, "{U}{G}", true)

	if err := g.CastSpell(me.ID, spell, CastSpellParams{FromZone: "exile", Strict: true, AutoTap: true,
		LoyaltyPayments: []LoyaltyPayment{{PermanentID: a, Amount: 1}}}); err != nil {
		t.Fatalf("auto-tapped cast with loyalty: %v", err)
	}
	g.WithWriteLock(func() {
		if c := g.findBattlefieldCardLocked(forest); c == nil || !c.Tapped {
			t.Error("the Forest was not tapped for {G}")
		}
	})
	if got := walkerLoyalty(t, g, a); got != 1 {
		t.Errorf("loyalty = %d, want 1", got)
	}
}

// A walker that gives up its last loyalty is put into its owner's
// graveyard by the state check (CR 704.5i), with the spell still cast.
func TestLoyaltyPaidToZeroPutsTheWalkerAway(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	advanceTo(t, g, StepPrecombatMain)
	a := seedWalker(g, me.ID, "Walker A", 2)
	spell := loyaltyExile(t, g, me.ID, them.ID, "{1}{R}", true)

	if err := g.CastSpell(me.ID, spell, CastSpellParams{FromZone: "exile", Strict: true,
		LoyaltyPayments: []LoyaltyPayment{{PermanentID: a, Amount: 2}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	g.RunStateChecksForTest()
	gone := false
	g.WithWriteLock(func() { gone = g.findBattlefieldCardLocked(a) == nil })
	if !gone {
		t.Error("a walker with no loyalty stayed on the battlefield")
	}
	if !onStack(g, spell) {
		t.Error("the spell is not on the stack")
	}
}

// Every refusal leaves the board as it was: no loyalty removed, the card
// still in exile.
func TestLoyaltyPaymentRefusals(t *testing.T) {
	cases := []struct {
		name  string
		cost  string
		grant bool
		pays  func(mine, theirs, other uuid.UUID) []LoyaltyPayment
		want  error
	}{
		{"no grant", "{1}{U}", false, func(m, _, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: m, Amount: 1}}
		}, ErrInvalidParam},
		{"more than the cost", "{1}{U}", true, func(m, _, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: m, Amount: 3}}
		}, ErrInvalidParam},
		{"colourless symbol", "{C}", true, func(m, _, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: m, Amount: 1}}
		}, ErrInvalidParam},
		{"more than its loyalty", "{4}{U}", true, func(m, _, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: m, Amount: 5}}
		}, ErrInsufficientLoyalty},
		{"an opponent's walker", "{1}{U}", true, func(_, th, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: th, Amount: 1}}
		}, ErrCardCallerMismatch},
		{"not a planeswalker", "{1}{U}", true, func(_, _, o uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: o, Amount: 1}}
		}, ErrNotAPlaneswalker},
		{"zero", "{1}{U}", true, func(m, _, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: m, Amount: 0}}
		}, ErrInvalidParam},
		{"one walker twice", "{1}{U}", true, func(m, _, _ uuid.UUID) []LoyaltyPayment {
			return []LoyaltyPayment{{PermanentID: m, Amount: 1}, {PermanentID: m, Amount: 1}}
		}, ErrInvalidParam},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			me, them := g.Seats[0], g.Seats[1]
			advanceTo(t, g, StepPrecombatMain)
			mine := seedWalker(g, me.ID, "Mine", 4)
			theirs := seedWalker(g, them.ID, "Theirs", 4)
			other := pushBattlefieldForTest(g, me.ID, "Bear", "Creature — Bear", "")
			g.WithWriteLock(func() {
				if c := g.findBattlefieldCardLocked(other); c != nil {
					c.Counters = map[string]int{CounterLoyalty: 4}
				}
			})
			spell := loyaltyExile(t, g, me.ID, them.ID, tc.cost, tc.grant)
			err := g.CastSpell(me.ID, spell, CastSpellParams{FromZone: "exile", Strict: true,
				LoyaltyPayments: tc.pays(mine, theirs, other)})
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if got := walkerLoyalty(t, g, mine); got != 4 {
				t.Errorf("loyalty = %d after a refusal, want 4", got)
			}
			g.WithWriteLock(func() {
				if _, ok := g.cardInZoneLocked(g.Exile, spell); !ok {
					t.Error("the card left exile on a refused cast")
				}
			})
		})
	}
}

// A cast whose loyalty leaves the pool short is refused with what is
// missing, and pays nothing.
func TestLoyaltyShortCastIsRefused(t *testing.T) {
	g := newActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	advanceTo(t, g, StepPrecombatMain)
	a := seedWalker(g, me.ID, "Walker A", 4)
	spell := loyaltyExile(t, g, me.ID, them.ID, "{2}{U}", true)
	err := g.CastSpell(me.ID, spell, CastSpellParams{FromZone: "exile", Strict: true,
		LoyaltyPayments: []LoyaltyPayment{{PermanentID: a, Amount: 2}}})
	if !errors.Is(err, ErrInsufficientMana) {
		t.Fatalf("err = %v, want ErrInsufficientMana", err)
	}
	if got := walkerLoyalty(t, g, a); got != 4 {
		t.Errorf("loyalty = %d, want 4", got)
	}
}

// The strike itself: coloured before generic, plain before Phyrexian,
// {C} and snow never, X at its announced value.
func TestLoyaltyAdjusted(t *testing.T) {
	cases := []struct {
		cost string
		n, x int
		want string
		cap  int
	}{
		{"{2}{U}{B}", 2, 0, "{2}", 4},
		{"{2}{U}{B}", 3, 0, "{1}", 4},
		{"{X}{R}", 3, 2, "{0}", 3},
		{"{1}{C}", 1, 0, "{C}", 1},
		{"{S}{G}", 1, 0, "{S}", 1},
		{"{B/P}{U}", 1, 0, "{B/P}", 2},
		{"{W/U}{G}", 1, 0, "{W/U}", 2},
	}
	for _, tc := range cases {
		cost, err := ParseCost(tc.cost)
		if err != nil {
			t.Fatalf("%s: %v", tc.cost, err)
		}
		got := loyaltyAdjusted(cost, tc.n, tc.x, 0)
		if s := costString(got); s != tc.want {
			t.Errorf("%s with %d loyalty (X=%d) = %s, want %s", tc.cost, tc.n, tc.x, s, tc.want)
		}
		if c := loyaltyCapacity(cost, tc.x); c != tc.cap {
			t.Errorf("%s capacity = %d, want %d", tc.cost, c, tc.cap)
		}
	}
}

// costString renders a settled cost for the table above.
func costString(c ParsedCost) string {
	s := ""
	if c.Generic > 0 || len(c.Required) == 0 {
		s = "{" + itoaTest(c.Generic) + "}"
	}
	for _, r := range c.Required {
		s += "{" + r.String() + "}"
	}
	return s
}

func itoaTest(n int) string {
	if n == 0 {
		return "0"
	}
	out := ""
	for n > 0 {
		out = string(rune('0'+n%10)) + out
		n /= 10
	}
	return out
}
