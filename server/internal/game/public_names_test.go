package game

import (
	"testing"

	"github.com/google/uuid"
)

// public_names_test.go — #3609. An event names a token while it can
// still be found, so the log can say "Goblin token" after the token has
// ceased to exist; and never names anything hidden.

func publicToken(g *Game, owner *Player, name string) uuid.UUID {
	id := pushToken(g, owner, name, "Token Creature — Goblin")
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(id)
		for _, s := range g.Seats {
			c.AddKnower(s.ID)
		}
	})
	return id
}

func lastPublicNamesEvent(g *Game, kind EventKind) Event {
	for i := len(g.Events) - 1; i >= 0; i-- {
		if g.Events[i].Kind == kind {
			return g.Events[i]
		}
	}
	return Event{}
}

func TestAnEventCapturesTheNameOfAPublicToken(t *testing.T) {
	g := newActiveGame(t)
	id := publicToken(g, g.Seats[0], "Goblin Instigator")
	g.WithWriteLock(func() {
		g.EmitEvent(Event{Kind: EventCounterPlaced, CardID: id})
	})
	ev := lastPublicNamesEvent(g, EventCounterPlaced)
	if got := ev.PublicNames[id]; got != "Goblin Instigator" {
		t.Errorf("PublicNames[token] = %q, want its name", got)
	}
}

func TestTheCeaseToExistEventKeepsTheTokensName(t *testing.T) {
	g := newActiveGame(t)
	id := publicToken(g, g.Seats[0], "Goblin Instigator")
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(id); err != nil {
			t.Fatalf("BounceToHandForEffect: %v", err)
		}
	})
	settle(g)
	nowhere(t, g, id)

	var ev Event
	for _, e := range g.Events {
		if e.Kind == EventZoneMove && e.CardID == id && e.NewZone == "" {
			ev = e
		}
	}
	if ev.Seq == 0 {
		t.Fatal("no ceased-to-exist move was emitted")
	}
	if got := ev.PublicNames[id]; got != "Goblin Instigator" {
		t.Errorf("the ceasing event names the token %q, want its name (it is in no zone by emit time)", got)
	}
}

// A token that is not known to every seat, a face-down one and a plain
// card are never captured: the fallback must stay fail-closed.
func TestHiddenObjectsAreNeverNamedOnAnEvent(t *testing.T) {
	g := newActiveGame(t)

	oneSeat := pushToken(g, g.Seats[0], "Secret Token", "Token Creature — Spy")
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(oneSeat)
		c.AddKnower(g.Seats[0].ID)
	})

	faceDown := publicToken(g, g.Seats[0], "Face Down Token")
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(faceDown)
		c.FaceDown = true
	})

	card := NewCard("Hidden Card", g.Seats[1].ID)
	g.WithWriteLock(func() {
		for _, s := range g.Seats {
			card.AddKnower(s.ID)
		}
		g.Seats[1].Hand.PushTop(card)
		g.EmitEvent(Event{Kind: EventZoneMove, CardID: oneSeat, Target: faceDown, Source: card.InstanceID})
	})
	ev := lastPublicNamesEvent(g, EventZoneMove)
	if len(ev.PublicNames) != 0 {
		t.Errorf("PublicNames = %v, want none: nothing here is public", ev.PublicNames)
	}
}

// A spell copy's own events name it, the one emitted after it has left the
// stack included; the original, a card, is still never captured (#7596).
func TestEventsNameACopyOfASpellButNotTheSpell(t *testing.T) {
	g := newActiveGame(t)
	orig, cp := copyOfSpellForTest(t, g, g.Seats[0].ID)
	g.WithWriteLock(func() {
		g.EmitEvent(Event{Kind: EventVoteCast, Source: cp, Target: orig})
	})
	ev := lastPublicNamesEvent(g, EventVoteCast)
	if got := ev.PublicNames[cp]; got != "Lightning Bolt" {
		t.Errorf("PublicNames[copy] = %q, want its name", got)
	}
	if got, ok := ev.PublicNames[orig]; ok {
		t.Errorf("the original spell is captured as %q; the view names it", got)
	}
	g.WithWriteLock(func() { g.ceaseToExistLocked(cp) })
	if got := lastPublicNamesEvent(g, EventZoneMove).PublicNames[cp]; got != "Lightning Bolt" {
		t.Errorf("the ceasing event names the copy %q, want its name", got)
	}
}

// The same events name nothing when the copy is face down.
func TestEventsNeverNameAFaceDownCopyOfASpell(t *testing.T) {
	g := newActiveGame(t)
	_, cp := copyOfSpellForTest(t, g, g.Seats[0].ID)
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(cp)
		c.FaceDown = true
		g.EmitEvent(Event{Kind: EventVoteCast, Source: cp})
		g.ceaseToExistLocked(cp)
	})
	for _, kind := range []EventKind{EventVoteCast, EventZoneMove} {
		if ev := lastPublicNamesEvent(g, kind); len(ev.PublicNames) != 0 {
			t.Errorf("%s names a face-down copy: %v", kind, ev.PublicNames)
		}
	}
}

// #7646: a card whose name can change is captured under the name it has
// now, in a public zone only. An ordinary permanent is not worth the bytes.
func TestAnEventKeepsTheNameOfACardThatCanChangeIt(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	faces := func() Card {
		c := NewCard("", me.ID)
		c.Layout = LayoutTransform
		c.Faces = []Face{{Name: "Day Side", TypeLine: "Creature — Human"}, {Name: "Night Side", TypeLine: "Creature — Werewolf"}}
		c.SetFace(1)
		return c
	}
	ordinary := func() Card { return NewCard("Grizzly Bears", me.ID) }
	for _, tc := range []struct {
		name string
		zone *Zone
		card Card
		edit func(*Card)
		want string
	}{
		{"back face on the battlefield", g.Battlefield, faces(), nil, "Night Side"},
		{"in exile", g.Exile, faces(), nil, "Night Side"},
		{"in a hand", me.Hand, faces(), nil, ""},
		{"in a library", me.Library, faces(), nil, ""},
		{"face down", g.Exile, faces(), func(c *Card) { c.SetFaceDown(FaceDownPermitted) }, ""},
		{"known to one seat", g.Exile, faces(), func(c *Card) { c.KnownBy = map[uuid.UUID]bool{me.ID: true} }, ""},
		{"an ordinary spell", g.Stack, ordinary(), nil, "Grizzly Bears"},
		{"an ordinary permanent", g.Battlefield, ordinary(), nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.card
			for _, s := range g.Seats {
				c.AddKnower(s.ID)
			}
			if tc.edit != nil {
				tc.edit(&c)
			}
			g.WithWriteLock(func() {
				tc.zone.PushTop(c)
				g.EmitEvent(Event{Kind: EventPhaseIn, CardID: c.InstanceID})
			})
			if got := lastPublicNamesEvent(g, EventPhaseIn).NamesThen[c.InstanceID]; got != tc.want {
				t.Errorf("captured %q, want %q", got, tc.want)
			}
		})
	}
}
