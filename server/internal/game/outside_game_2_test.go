package game

import (
	"testing"

	"github.com/google/uuid"
)

// outside_game_2_test.go — S82 seam S8-11: the doors between outside the
// game and exile, the hand, and another player's container.

func playtestCard(name, typeLine, cost string) Card {
	c := sbCard(name, typeLine)
	c.ManaCost = cost
	c.Printed = &PrintedFacts{SetCode: "mb2", PromoTypes: []string{"playtest"}}
	return c
}

// A card exiled from outside face up is in exile, public, linked to the
// object that exiled it, and announced as a move from outside the game.
func TestExileFromOutsideFaceUpIsPublicAndLinked(t *testing.T) {
	g := newSideboardGame(t, sbCard("Lightning Bolt", "Instant"))
	me, opp := g.Seats[0], g.Seats[1]
	id := me.SideboardCards()[0].InstanceID
	link := PermissionCardRef{ID: uuid.New(), Epoch: 3}
	var ok bool
	g.WithWriteLock(func() {
		ok = g.ExileFromOutsideForEffect(OutsideExile{Player: me.ID, CardID: id, Link: link})
	})
	if !ok {
		t.Fatal("the exile was refused for a card in the container")
	}
	if me.Sideboard.Contains(id) {
		t.Error("the card is still outside the game")
	}
	c := findZoneCard(g.Exile, id)
	if c == nil {
		t.Fatal("the card is not in exile")
	}
	if c.FaceDown || !c.IsKnownTo(opp.ID) {
		t.Errorf("a face-up exile is not public: faceDown=%v knownByOpp=%v", c.FaceDown, c.IsKnownTo(opp.ID))
	}
	if c.ExiledWith != link {
		t.Errorf("ExiledWith = %+v, want %+v", c.ExiledWith, link)
	}
	if c.Owner != me.ID {
		t.Errorf("owner %v, want %v", c.Owner, me.ID)
	}
	found := false
	for _, ev := range g.Events {
		if ev.Kind == EventZoneMove && ev.CardID == id && ev.OldZone == ZoneOutside && ev.NewZone == ZoneExile {
			found = true
		}
	}
	if !found {
		t.Error("no zone move from outside to exile was announced")
	}
	// A card that is not in the container is refused, and a second exile
	// of the same card moves nothing.
	g.WithWriteLock(func() {
		ok = g.ExileFromOutsideForEffect(OutsideExile{Player: me.ID, CardID: id})
	})
	if ok {
		t.Error("a card already in exile was exiled again from outside")
	}
	g.WithWriteLock(func() {
		ok = g.ExileFromOutsideForEffect(OutsideExile{Player: opp.ID, CardID: id})
	})
	if ok {
		t.Error("another player's container was opened")
	}
}

// A hidden exile from outside is face down, seen only by the linked
// object's controller (the imprint kind), and still linked.
func TestExileFromOutsideHiddenIsFaceDown(t *testing.T) {
	g := newSideboardGame(t, sbCard("Lightning Bolt", "Instant"))
	me, opp := g.Seats[0], g.Seats[1]
	src := pushCreatureToBattlefield(t, g, me)
	srcCard := findZoneCard(g.Battlefield, src)
	link := PermissionCardRef{ID: src, Epoch: srcCard.ObjectEpoch}
	id := me.SideboardCards()[0].InstanceID
	g.WithWriteLock(func() {
		g.ExileFromOutsideForEffect(OutsideExile{Player: me.ID, CardID: id, FaceDown: FaceDownHidden, Link: link})
	})
	c := findZoneCard(g.Exile, id)
	if c == nil || !c.FaceDown {
		t.Fatalf("the card is not face down in exile: %+v", c)
	}
	if c.IsKnownTo(opp.ID) {
		t.Error("an opponent may look at the hidden card")
	}
	if !c.IsKnownTo(me.ID) {
		t.Error("the exiler may not look at the hidden card")
	}
	var linked []*Card
	g.WithWriteLock(func() { linked = g.ExiledWithForEffect(link) })
	if len(linked) != 1 || linked[0].InstanceID != id {
		t.Errorf("ExiledWithForEffect = %v, want the hidden card", linked)
	}
}

// A card put from the hand outside the game is a new object in its
// owner's container, known only to them.
func TestPutFromHandOutsideLandsInTheContainer(t *testing.T) {
	g := newSideboardGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	card := me.Hand.Cards[0]
	card.AddKnower(opp.ID)
	me.Hand.Cards[0] = card
	if err := func() (err error) {
		g.WithWriteLock(func() { err = g.PutFromHandOutsideForEffect(me.ID, card.InstanceID) })
		return
	}(); err != nil {
		t.Fatalf("PutFromHandOutsideForEffect: %v", err)
	}
	if me.Hand.Contains(card.InstanceID) || !me.Sideboard.Contains(card.InstanceID) {
		t.Fatal("the card did not move from the hand to the container")
	}
	c := findZoneCard(me.Sideboard, card.InstanceID)
	if c.IsKnownTo(opp.ID) || !c.IsKnownTo(me.ID) {
		t.Error("the card outside the game is not known to its owner alone")
	}
	var err error
	g.WithWriteLock(func() { err = g.PutFromHandOutsideForEffect(me.ID, card.InstanceID) })
	if err == nil {
		t.Error("a card no longer in the hand was moved again")
	}
	g.WithWriteLock(func() { err = g.PutFromHandOutsideForEffect(opp.ID, me.Hand.Cards[0].InstanceID) })
	if err == nil {
		t.Error("a card in another player's hand was moved")
	}
}

// A given card changes owner and container, and the recipient may then be
// granted the free cast over it from their own container.
func TestGiveOutsideCardChangesOwner(t *testing.T) {
	g := outsideGameInMain(t, outsideCreature("Big Eldrazi", "{10}"))
	me, opp := g.Seats[0], g.Seats[1]
	id := me.SideboardCards()[0].InstanceID
	var ok bool
	g.WithWriteLock(func() { ok = g.GiveOutsideCardForEffect(me.ID, opp.ID, id) })
	if !ok {
		t.Fatal("the gift was refused")
	}
	if me.Sideboard.Contains(id) || opp.Sideboard == nil || !opp.Sideboard.Contains(id) {
		t.Fatal("the card did not move to the recipient's container")
	}
	c := findZoneCard(opp.Sideboard, id)
	if c.Owner != opp.ID || !c.IsKnownTo(opp.ID) {
		t.Errorf("owner %v knownByRecipient %v", c.Owner, c.IsKnownTo(opp.ID))
	}
	g.WithWriteLock(func() { ok = g.FreeCastFromOutsideForEffect(me.ID, uuid.New(), id, "Test") })
	if ok {
		t.Error("the giver could still be granted a cast of a card they no longer own")
	}
	g.WithWriteLock(func() { ok = g.FreeCastFromOutsideForEffect(opp.ID, uuid.New(), id, "Test") })
	if !ok {
		t.Error("the recipient could not be granted the cast")
	}
	g.WithWriteLock(func() { ok = g.GiveOutsideCardForEffect(me.ID, opp.ID, id) })
	if ok {
		t.Error("a card the giver no longer owns was given again")
	}
}

// The random look draws from the seated sideboard, at most n, never a
// card copy.
func TestLookAtRandomOutsideCardsDrawsFromTheSideboard(t *testing.T) {
	side := []Card{sbCard("A", "Instant"), sbCard("B", "Instant"), sbCard("C", "Instant"), sbCard("D", "Instant"), sbCard("E", "Instant")}
	g := newSideboardGame(t, side...)
	me := g.Seats[0]
	var got []uuid.UUID
	g.WithWriteLock(func() { got = g.LookAtRandomOutsideCardsForEffect(me.ID, uuid.New(), 4) })
	if len(got) != 4 {
		t.Fatalf("looked at %d cards, want 4", len(got))
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range got {
		if !me.Sideboard.Contains(id) || seen[id] {
			t.Errorf("card %v is not a distinct sideboard card", id)
		}
		seen[id] = true
	}
	g.WithWriteLock(func() { got = g.LookAtRandomOutsideCardsForEffect(me.ID, uuid.New(), 9) })
	if len(got) != 5 {
		t.Errorf("a five-card sideboard showed %d cards for nine", len(got))
	}
}

// Playtest Wish's right plays a playtest card from the sideboard and
// nothing else, and mana of any type pays for it.
func TestOutsidePlaytestRightOpensOnlyPlaytestCards(t *testing.T) {
	g := outsideGameInMain(t,
		playtestCard("Playtest Bear", "Creature — Bear", "{G}"),
		outsideCreature("Plain Bear", "{G}"))
	me := g.Seats[0]
	var pt, plain uuid.UUID
	for _, c := range me.SideboardCards() {
		if c.Name == "Playtest Bear" {
			pt = c.InstanceID
		} else {
			plain = c.InstanceID
		}
	}
	var ok bool
	g.WithWriteLock(func() { ok = g.GrantOutsidePlayPlaytestRightForEffect(me.ID, uuid.New(), "Playtest Wish") })
	if !ok {
		t.Fatal("the right was not stored")
	}
	if err := g.CastSpell(me.ID, plain, CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Fatal("a card that is not a playtest card was cast through the right")
	}
	me.ManaPool.AddMana(ManaToken{Color: "R"})
	if err := g.CastSpell(me.ID, pt, CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("the playtest card was not cast with red mana for {G}: %v", err)
	}
	if !g.Stack.Contains(pt) {
		t.Error("the playtest card is not on the stack")
	}
}
