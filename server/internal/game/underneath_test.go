package game

import (
	"testing"

	"github.com/google/uuid"
)

// underneath_test.go — S82 GAP10 seam S10-12 (ADR 0235): cards underneath a
// permanent.

func underneathTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g := newActiveGameWithSeats(t, 2)
	toMainPhase(t, g)
	return g, g.Seats[0]
}

func underneathPermanent(g *Game, p *Player, name, typeLine string) uuid.UUID {
	c := NewCard(name, p.ID)
	c.TypeLine = typeLine
	g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
	return c.InstanceID
}

func underneathOutside(g *Game, p *Player, name, typeLine string) uuid.UUID {
	c := NewCard(name, p.ID)
	c.TypeLine = typeLine
	g.WithWriteLock(func() {
		if p.Sideboard == nil {
			p.Sideboard = newZone(ZoneOutside, p.ID)
		}
		p.Sideboard.PushTop(c)
	})
	return c.InstanceID
}

func underneathNames(g *Game, holder uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() {
		for _, c := range g.CardsUnderneathForEffect(holder) {
			out = append(out, c.Name)
		}
	})
	return out
}

// A card from outside the game goes under the permanent, rides its zone
// changes, a clone and a snapshot round trip.
func TestUnderneathPileGoesWhereverTheCardGoes(t *testing.T) {
	g, me := underneathTable(t)
	mover := underneathPermanent(g, me, "Test Mover", "Artifact — Vehicle")
	m1 := underneathOutside(g, me, "Mountain", "Basic Land — Mountain")
	m2 := underneathOutside(g, me, "Mountain", "Basic Land — Mountain")
	var n int
	g.WithWriteLock(func() { n = g.PutUnderneathFromOutsideForEffect(me.ID, mover, []uuid.UUID{m1, m2}) })
	if n != 2 || len(underneathNames(g, mover)) != 2 || me.Sideboard.Contains(m1) {
		t.Fatalf("put %d, pile %v; the Mountains should have left the sideboard", n, underneathNames(g, mover))
	}
	// Nothing in a zone: the index does not find them.
	g.WithWriteLock(func() {
		if z := g.findCardZoneLocked(m1); z != nil {
			t.Errorf("a card underneath is in %v", z.Kind)
		}
	})
	clone := g.Clone()
	g2, err := throughJSON(t, g.CaptureSnapshot()).RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if got := underneathNames(g2, mover); len(got) != 2 {
		t.Errorf("restored pile %v", got)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, mover); err != nil {
		t.Fatalf("bounce: %v", err)
	}
	if !me.Hand.Contains(mover) || len(underneathNames(g, mover)) != 2 {
		t.Errorf("after the bounce the pile is %v", underneathNames(g, mover))
	}
	if len(underneathNames(clone, mover)) != 2 {
		t.Error("the clone lost the pile")
	}
}

// Covering takes the permanent off the battlefield with no leave event; a
// token is not a card and is gone.
func TestCoverWithTakesThePermanentSilently(t *testing.T) {
	g, me := underneathTable(t)
	scrap := underneathPermanent(g, me, "Test Scrap", "Artifact Creature — Construct")
	relic := underneathPermanent(g, me, "Test Relic", "Artifact")
	tok := NewCard("Treasure", me.ID)
	tok.TypeLine = "Token Artifact — Treasure"
	g.WithWriteLock(func() { g.Battlefield.PushTop(tok) })
	events := len(g.Events)
	var ok1, ok2, self bool
	g.WithWriteLock(func() {
		g.CardsUnderneathForEffect(scrap)
		ok1 = g.CoverWithForEffect(scrap, relic)
		ok2 = g.CoverWithForEffect(scrap, tok.InstanceID)
		self = g.CoverWithForEffect(scrap, scrap)
	})
	if !ok1 || !ok2 || self {
		t.Fatalf("cover relic %v, token %v, itself %v", ok1, ok2, self)
	}
	if g.Battlefield.Contains(relic) || g.Battlefield.Contains(tok.InstanceID) {
		t.Error("a covered permanent is still on the battlefield")
	}
	if got := underneathNames(g, scrap); len(got) != 1 || got[0] != "Test Relic" {
		t.Errorf("pile %v, want the relic only", got)
	}
	for _, ev := range g.Events[events:] {
		if ev.Kind == EventLTB || ev.Kind == EventZoneMove {
			t.Errorf("covering emitted %v", ev.Kind)
		}
	}
}

// "Put all cards underneath it onto the battlefield": each card enters
// under the putting player, wherever the holder now is; a nonpermanent card
// stays outside the game.
func TestPutUnderneathOntoBattlefield(t *testing.T) {
	g, me := underneathTable(t)
	opp := g.Seats[1]
	mover := underneathPermanent(g, me, "Test Mover", "Artifact — Vehicle")
	m1 := underneathOutside(g, me, "Mountain", "Basic Land — Mountain")
	relic := underneathOutside(g, opp, "Their Relic", "Artifact")
	bolt := underneathOutside(g, me, "Test Bolt", "Instant")
	g.WithWriteLock(func() {
		g.PutUnderneathFromOutsideForEffect(me.ID, mover, []uuid.UUID{m1, bolt})
		g.PutUnderneathFromOutsideForEffect(opp.ID, mover, []uuid.UUID{relic})
	})
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, mover); err != nil {
		t.Fatalf("to graveyard: %v", err)
	}
	var err error
	g.WithWriteLock(func() { err = g.PutUnderneathOntoBattlefieldForEffect(mover, me.ID) })
	if err != nil {
		t.Fatalf("put onto the battlefield: %v", err)
	}
	c, ok := g.battlefieldCardForTest(m1)
	if !ok || c.Controller != me.ID {
		t.Fatalf("the Mountain: on battlefield %v, controller %v", ok, c.Controller)
	}
	r, ok := g.battlefieldCardForTest(relic)
	if !ok || r.Controller != me.ID || r.Owner != opp.ID {
		t.Errorf("their relic: on battlefield %v, controller %v owner %v", ok, r.Controller, r.Owner)
	}
	if !me.Sideboard.Contains(bolt) {
		t.Error("the instant did not stay outside the game")
	}
	if len(underneathNames(g, mover)) != 0 {
		t.Error("the pile was not emptied")
	}
	entered := 0
	for _, ev := range g.Events {
		if ev.Kind == EventETB && (ev.CardID == m1 || ev.CardID == relic) {
			entered++
		}
	}
	if entered != 2 {
		t.Errorf("%d enters events, want 2", entered)
	}
}

func (g *Game) battlefieldCardForTest(id uuid.UUID) (Card, bool) {
	var c Card
	var ok bool
	g.WithWriteLock(func() {
		var p *Card
		p, ok = g.battlefieldCardLocked(id)
		if ok {
			c = *p
		}
	})
	return c, ok
}
