package game

import (
	"testing"

	"github.com/google/uuid"
)

// oathbreaker_official_rules_test.go: ADR 0249's rules as the owner read
// them at oathbreakermtg.org/rules on 2026-12-26 (#8522). One test per
// official rule this file pins:
//
//   - 906.10, the Oathbreaker's return: "If an Oathbreaker would be exiled
//     from anywhere or put into its owner's hand, graveyard, or library
//     from anywhere, its owner may put it into the command zone instead."
//     A replacement, asked before the move, from every zone.
//   - 906.3c, Oathbreakers are subject to the legend rule.
//   - 906.13, abilities that refer to cards owned outside the game don't
//     function.

// oathbreakerOnBattlefield casts seat 0's Oathbreaker and resolves it, so
// it is on the battlefield with its loyalty.
func oathbreakerOnBattlefield(t *testing.T) (*Game, *Player, uuid.UUID) {
	t.Helper()
	g := newOathbreakerTable(t)
	me := g.Seats[0]
	ob, _ := commandCards(t, me)
	addMana(me, 6)
	if err := g.CastSpell(me.ID, ob.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast the Oathbreaker: %v", err)
	}
	resolveTop(t, g)
	if !g.Battlefield.Contains(ob.InstanceID) {
		t.Fatal("the Oathbreaker did not resolve onto the battlefield")
	}
	return g, me, ob.InstanceID
}

// answerOathbreakerReturn answers the one rule 906.10 prompt for id.
func answerOathbreakerReturn(t *testing.T, g *Game, owner *Player, id uuid.UUID, apply bool) {
	t.Helper()
	prompt := pendingChoiceOfKind(g, PendingChoiceOptionalReplacement)
	if prompt == nil {
		t.Fatalf("no rule 906.10 prompt; pending %v", g.PendingChoices)
	}
	if prompt.Chooser != owner.ID {
		t.Fatalf("prompt chooser = %s, want the owner %s", prompt.Chooser, owner.ID)
	}
	if err := g.ResolveOptionalReplacement(prompt.ID, owner.ID, apply); err != nil {
		t.Fatalf("ResolveOptionalReplacement: %v", err)
	}
	if g.commanderReturnOpenLocked() {
		t.Error("CR 903.9a asked again after rule 906.10 was answered")
	}
}

// 906.10 from the battlefield, to exile and to a graveyard: the owner is
// asked BEFORE the move, and "yes" sends it home without it ever reaching
// the graveyard or exile.
func TestOathbreakerReturnIsAReplacementFromTheBattlefield(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(g *Game, id uuid.UUID) error
		dest func(g *Game, p *Player) *Zone
	}{
		{"exiled", func(g *Game, id uuid.UUID) error { return g.ExileCardForEffect(id) }, func(g *Game, _ *Player) *Zone { return g.Exile }},
		{"destroyed", func(g *Game, id uuid.UUID) error { return g.DestroyPermanentForEffect(id) }, func(_ *Game, p *Player) *Zone { return p.Graveyard }},
	} {
		for _, apply := range []bool{true, false} {
			name := tc.name + "/decline"
			if apply {
				name = tc.name + "/accept"
			}
			t.Run(name, func(t *testing.T) {
				g, me, id := oathbreakerOnBattlefield(t)
				var err error
				g.WithWriteLock(func() { err = tc.do(g, id) })
				if err != nil {
					t.Fatal(err)
				}
				if !g.Battlefield.Contains(id) {
					t.Fatal("the Oathbreaker moved before its owner was asked (906.10 is a replacement)")
				}
				answerOathbreakerReturn(t, g, me, id, apply)
				if apply {
					assertOnlyIn(t, id, me.Command, g.Battlefield, me.Graveyard, g.Exile)
				} else {
					assertOnlyIn(t, id, tc.dest(g, me), g.Battlefield, me.Command)
				}
			})
		}
	}
}

// 906.10 "from anywhere": a state-based death (no loyalty), a discard from
// the hand and a mill from the library are each asked before the move.
func TestOathbreakerReturnIsAReplacementFromAnywhere(t *testing.T) {
	t.Run("no loyalty", func(t *testing.T) {
		g, me, id := oathbreakerOnBattlefield(t)
		g.WithWriteLock(func() {
			c := g.findCardByIDLocked(id)
			c.Counters = map[string]int{}
			g.runStateChecksLocked()
		})
		answerOathbreakerReturn(t, g, me, id, true)
		assertOnlyIn(t, id, me.Command, g.Battlefield, me.Graveyard)
	})
	t.Run("discarded", func(t *testing.T) {
		g := newOathbreakerTable(t)
		me := g.Seats[0]
		ob, _ := commandCards(t, me)
		var err error
		g.WithWriteLock(func() {
			if _, err = MoveCard(me.Command, me.Hand, ob.InstanceID); err != nil {
				return
			}
			err = g.DiscardCardsKeyedForEffect(me.ID, []uuid.UUID{ob.InstanceID}, uuid.Nil, KeyedTail{})
		})
		if err != nil {
			t.Fatal(err)
		}
		answerOathbreakerReturn(t, g, me, ob.InstanceID, true)
		assertOnlyIn(t, ob.InstanceID, me.Command, me.Hand, me.Graveyard)
	})
	t.Run("milled", func(t *testing.T) {
		g := newOathbreakerTable(t)
		me := g.Seats[0]
		ob, _ := commandCards(t, me)
		var err error
		g.WithWriteLock(func() {
			c, _ := me.Command.Remove(ob.InstanceID)
			me.Library.PushTop(c)
			err = g.MillNForEffect(me.ID, 1)
		})
		if err != nil {
			t.Fatal(err)
		}
		if !me.Library.Contains(ob.InstanceID) {
			t.Fatal("the Oathbreaker was milled before its owner was asked")
		}
		answerOathbreakerReturn(t, g, me, ob.InstanceID, true)
		assertOnlyIn(t, ob.InstanceID, me.Command, me.Library, me.Graveyard)
	})
}

// A move that lands the Oathbreaker without asking (a raw move standing in
// for a mana ability's cost, the one payment that can't ask, #8655) still gets CR 903.9a's question afterwards,
// so no route loses the return.
func TestOathbreakerUnaskedMoveStillOffersTheCommandZone(t *testing.T) {
	g, me, id := oathbreakerOnBattlefield(t)
	g.WithWriteLock(func() {
		if _, err := MoveCard(g.Battlefield, me.Graveyard, id); err != nil {
			t.Fatal(err)
		}
		g.runStateChecksLocked()
	})
	answerCommanderReturn(t, g, me, id, true)
	assertOnlyIn(t, id, me.Command, me.Graveyard)
}

// At a Commander table nothing changes: a commander headed for exile lands
// there and CR 903.9a asks afterwards (ADR 0115).
func TestCommanderTableKeepsCR9039a(t *testing.T) {
	g := newActiveGame(t)
	owner := g.Seats[0]
	id := seatCommander(t, g.Battlefield, owner)
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(id); err != nil {
			t.Fatal(err)
		}
	})
	if !g.Exile.Contains(id) {
		t.Fatal("a commander was not exiled first at a Commander table")
	}
	answerCommanderReturn(t, g, owner, id, true)
	assertOnlyIn(t, id, owner.Command, g.Exile)
}

// 906.3c: the Oathbreaker is subject to the legend rule.
func TestOathbreakerIsSubjectToTheLegendRule(t *testing.T) {
	g, me, id := oathbreakerOnBattlefield(t)
	g.WithWriteLock(func() {
		ob := g.findCardByIDLocked(id)
		twin := NewCard(ob.Name, me.ID)
		twin.TypeLine = ob.TypeLine
		twin.Controller = me.ID
		twin.Counters = map[string]int{"loyalty": 3}
		g.Battlefield.PushTop(twin)
		g.runStateChecksLocked()
	})
	if pendingChoiceOfKind(g, PendingChoiceLegendRule) == nil {
		t.Fatalf("no legend-rule choice with two of the Oathbreaker; pending %v", g.PendingChoices)
	}
}

// 906.13: nothing reaches outside the game at an Oathbreaker table. At a
// Commander table the pool is open as before.
func TestOathbreakerClosesTheOutsideTheGamePool(t *testing.T) {
	g := newOathbreakerTable(t)
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			if g.outsidePoolOpenLocked(p.ID) {
				t.Errorf("seat %s can reach outside the game at an Oathbreaker table", p.Name)
			}
		}
	})
	c := newActiveGame(t)
	c.WithWriteLock(func() {
		if !c.outsidePoolOpenLocked(c.Seats[0].ID) {
			t.Error("the outside-the-game pool closed at a Commander table")
		}
	})
}
