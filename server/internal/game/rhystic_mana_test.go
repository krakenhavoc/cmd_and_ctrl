package game

import (
	"testing"

	"github.com/google/uuid"
)

// rhystic_mana_test.go — S82 (#5458), ADR 0150's amendment of 2026-11-30:
// a mana ability whose mana waits on "unless any player pays {1}"
// (CR 605.1a, 605.3b, 118.12, 101.4).

func pushRhysticSource(g *Game, owner *Player) uuid.UUID {
	id := pushColouredCreature(g, owner, "Cave", nil)
	c := findBattlefieldCard(g, id)
	c.TypeLine = "Land"
	c.ManaAbilities = []ManaAbilityShape{{
		TapCost: true, Produced: "{W|U|B|R|G}", Label: "Rhystic",
		UnlessAnyPlayerPays: "{1}",
	}}
	return id
}

func openPayUnless(g *Game) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoicePayUnless {
			return c
		}
	}
	return nil
}

// CR 101.4 / 118.12: every player is asked in turn from the active player;
// the mana is added only after all decline (CR 605.3b's resolution holds).
func TestCR11812ManaAbilityWaitsForEveryPlayerToDecline(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushRhysticSource(g, me)
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{Colors: []string{"B"}}); err != nil {
		t.Fatal(err)
	}
	for _, who := range []uuid.UUID{me.ID, opp.ID} {
		c := openPayUnless(g)
		if c == nil || c.Chooser != who {
			t.Fatalf("open offer %+v, want one for %s", c, who)
		}
		if me.ManaPool.Total() != 0 {
			t.Fatal("mana was added before everyone answered")
		}
		if err := g.ResolvePayUnless(c.ID, who, false); err != nil {
			t.Fatal(err)
		}
	}
	if me.ManaPool.Total() != 1 {
		t.Fatalf("pool total %d, want 1", me.ManaPool.Total())
	}
}

// CR 118.12: a payer ends the offer and no mana is added.
func TestCR11812ManaAbilityAddsNothingWhenAPlayerPays(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushRhysticSource(g, me)
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{Colors: []string{"B"}}); err != nil {
		t.Fatal(err)
	}
	c := openPayUnless(g)
	_ = g.ResolvePayUnless(c.ID, me.ID, false)
	g.WithWriteLock(func() { _ = g.AddManaForEffect(opp.ID, uuid.Nil, "{C}") })
	c = openPayUnless(g)
	if err := g.ResolvePayUnless(c.ID, opp.ID, true); err != nil {
		t.Fatal(err)
	}
	if me.ManaPool.Total() != 0 || opp.ManaPool.Total() != 0 || openPayUnless(g) != nil {
		t.Fatalf("pools %d/%d: the payer's {1} is spent and nothing is added", me.ManaPool.Total(), opp.ManaPool.Total())
	}
}

// The auto-tapper never plans such a row.
func TestAutoTapNeverPlansAnUnlessAnyPlayerPaysManaAbility(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	src := pushRhysticSource(g, me)
	var ok bool
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, src)
		ok = g.autoTapAcceptsBesidesManaCost(me.ID, *c, c.ManaAbilities[0], nil, nil)
	})
	if ok {
		t.Fatal("the auto-tapper accepts the row")
	}
}
