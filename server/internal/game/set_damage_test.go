package game

import (
	"testing"
)

// set_damage_test.go — S82: ModSetDamage, "if any source would deal 1 or
// more damage to a permanent or player this turn, it deals 2 damage to
// that permanent or player instead" (Equal Treatment).

func setter(t *testing.T, g *Game, d DamageSetting) {
	t.Helper()
	g.WithWriteLock(func() {
		if !g.SetDamageForEffect(d) {
			t.Fatalf("no setting registered for %+v", d)
		}
	})
}

// Any source's damage, to players and permanents, combat and noncombat
// alike, becomes 2: more is lowered, less is raised.
func TestSetDamageRaisesAndLowers(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := pushToughCreature(g, me, "Mine")
	theirs := pushToughCreature(g, opp, "Theirs")
	setter(t, g, DamageSetting{Controller: me.ID, Amount: 2, Label: "Equal Treatment"})
	oppLife, myLife := lifeOf(g, opp.ID), lifeOf(g, me.ID)

	dealToPlayer(t, g, mine, opp.ID, 5)
	dealToPlayer(t, g, theirs, me.ID, 1)
	dealToCreature(t, g, mine, theirs, 1)
	if got := lifeOf(g, opp.ID); got != oppLife-2 {
		t.Errorf("opponent life %d, want %d: 5 becomes 2", got, oppLife-2)
	}
	if got := lifeOf(g, me.ID); got != myLife-2 {
		t.Errorf("your life %d, want %d: an opponent's 1 becomes 2", got, myLife-2)
	}
	if got := damageOn(g, theirs); got != 2 {
		t.Errorf("their creature has %d damage, want 2: 1 becomes 2", got)
	}

	g.WithWriteLock(func() {
		g.markCombatDamageOnCardLocked(mine, 7, theirs, CombatStepRegular)
		g.markCombatDamageToPlayerLocked(opp.ID, mine, 4, CombatStepRegular)
	})
	if got := damageOn(g, mine); got != 2 {
		t.Errorf("your creature has %d damage, want 2: combat damage is set too", got)
	}
	if got := lifeOf(g, opp.ID); got != oppLife-4 {
		t.Errorf("opponent life %d, want %d: combat 4 becomes 2", got, oppLife-4)
	}
	if lines := g.DamageMultiplierLines(); len(lines) != 1 || lines[0] != "Sources deal exactly 2 damage this turn — Equal Treatment" {
		t.Errorf("banner lines %q", lines)
	}
}

// 0 damage is no damage (CR 120.8): nothing to set.
func TestSetDamageDoesNotApplyToZero(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := pushToughCreature(g, me, "Mine")
	setter(t, g, DamageSetting{Controller: me.ID, Amount: 2})
	start := lifeOf(g, opp.ID)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(mine, opp.ID, 0) })
	if got := lifeOf(g, opp.ID); got != start {
		t.Errorf("opponent life %d, want %d: 0 damage is not 1 or more", got, start)
	}
}

// Two settings to the same number commute (no CR 616 prompt); beside an
// adder the affected player orders them.
func TestSetDamageOrdering(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := pushToughCreature(g, me, "Mine")
	setter(t, g, DamageSetting{Controller: me.ID, Amount: 2})
	setter(t, g, DamageSetting{Controller: opp.ID, Amount: 2})
	start := lifeOf(g, opp.ID)
	dealToPlayer(t, g, mine, opp.ID, 6)
	if len(g.PendingChoices) != 0 {
		t.Fatalf("an order prompt was asked between two equal settings: %+v", g.PendingChoices[0])
	}
	if got := lifeOf(g, opp.ID); got != start-2 {
		t.Errorf("opponent life %d, want %d", got, start-2)
	}

	adder(t, g, DamageAddition{Controller: me.ID, Amount: 1, Sources: DamageSourcesYours})
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(mine, opp.ID, 1) })
	if len(g.PendingChoices) == 0 {
		t.Errorf("no CR 616.1 order prompt beside an adder")
	}
}

func TestSetDamageRegistrationRefusals(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	for name, d := range map[string]DamageSetting{
		"set to 0":                      {Controller: me.ID, Amount: 0},
		"negative":                      {Controller: me.ID, Amount: -1},
		"player recipients, no player":  {Controller: me.ID, Amount: 2, Recipients: DamageRecipientsPlayerAndTheirPermanents},
		"a player for other recipients": {Controller: me.ID, Amount: 2, Recipients: DamageRecipientsOpponents, Player: me.ID},
		"unknown sources":               {Controller: me.ID, Amount: 2, Sources: "theirs"},
	} {
		g.WithWriteLock(func() {
			if g.SetDamageForEffect(d) {
				t.Errorf("%s: registered", name)
			}
		})
	}
	for _, m := range []Mod{
		{Kind: ModSetDamage, Amount: 2, Next: true},
		{Kind: ModSetDamage, Amount: 2, NoncombatOnly: true},
		{Kind: ModSetDamage, Amount: 2, Then: "x"},
		{Kind: ModSetDamage, Amount: 2, Objects: []ObjectRef{{ID: g.Seats[1].ID}}},
	} {
		if multiplyDamageModProblem(m) == "" {
			t.Errorf("%q %+v passes", m.Kind, m)
		}
	}
	if p := multiplyDamageModProblem(Mod{Kind: ModSetDamage, Amount: 2}); p != "" {
		t.Errorf("a sound setting is refused: %s", p)
	}
}
