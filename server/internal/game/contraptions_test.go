package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// contraptions_test.go — the Contraption deck, assembling a Contraption,
// the sprockets and the crank, and the scrapheap (contraptions.go, the
// ADR 0207 amendment of 2026-12-02).

// contraptionCard is a Contraption card.
func contraptionCard(name string) Card {
	c := NewCard(name, uuid.Nil)
	c.TypeLine = "Artifact — Contraption"
	c.ContraptionBack = true
	return c
}

// contraptionDeck is n Contraption cards named "Contraption 1".."n".
func contraptionDeck(n int) []Card {
	out := make([]Card, n)
	for i := range out {
		out[i] = contraptionCard(fmt.Sprintf("Contraption %d", i+1))
	}
	return out
}

// newContraptionGame starts a two-seat game in which seat 0 plays with
// `contraptions` as its Contraption deck, with the mulligans kept.
func newContraptionGame(t *testing.T, seed uint64, contraptions ...Card) *Game {
	t.Helper()
	g := NewGame()
	for i := range 2 {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		if i == 0 {
			deck = append(deck, contraptions...)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(seed, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// putContraption puts a Contraption onto the battlefield under `owner`
// on sprocket s.
func putContraption(g *Game, owner uuid.UUID, name string, s int) uuid.UUID {
	c := contraptionCard(name)
	c.Owner, c.Controller, c.Sprocket = owner, owner, s
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// contraptionPending is the one pending choice of the given kind for chooser.
func contraptionPending(t *testing.T, g *Game, chooser uuid.UUID, kind PendingChoiceKind) *PendingChoice {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c.Chooser == chooser && c.Kind == kind {
			return c
		}
	}
	t.Fatalf("no pending %s for %v; pending %d", kind, chooser, len(g.PendingChoices))
	return nil
}

// assembleOnto answers the open sprocket prompt with sprocket s.
func assembleOnto(t *testing.T, g *Game, player uuid.UUID, s int) {
	t.Helper()
	c := contraptionPending(t, g, player, PendingChoiceOptionPick)
	if err := g.ResolveOptionPick(c.ID, player, s-1); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
}

// A Contraption card begins the game face down in its owner's
// Contraption deck in the command zone, never in the library, and out of
// reach of every lookup by ID.
func TestContraptionDeckSeatsFaceDownInTheCommandZone(t *testing.T) {
	g := newContraptionGame(t, 1, contraptionDeck(5)...)
	me, opp := g.Seats[0], g.Seats[1]
	deck := me.ContraptionDeckCards()
	if len(deck) != 5 {
		t.Fatalf("Contraption deck holds %d, want 5", len(deck))
	}
	if me.ContraptionDeck.Kind != ZoneCommand || me.ContraptionDeck.Owner != me.ID {
		t.Errorf("container is %s owned by %v", me.ContraptionDeck.Kind, me.ContraptionDeck.Owner)
	}
	if n := me.Library.Size() + me.Hand.Size() + me.Command.Size(); n != 100 {
		t.Errorf("library + hand + command = %d, want the deck's 100", n)
	}
	for _, c := range deck {
		if c.IsKnownTo(me.ID) || c.IsKnownTo(opp.ID) {
			t.Errorf("%s is known in a face-down deck", c.Name)
		}
		if _, ok := g.LookupCardForEffect(c.InstanceID); ok {
			t.Errorf("%s is reachable by LookupCardForEffect", c.Name)
		}
	}
	if opp.ContraptionDeckCards() != nil || me.AttractionDeckCards() != nil {
		t.Error("a Contraption reached the wrong supplementary deck")
	}
}

// Assemble: the player chooses a sprocket, and the top card of their
// Contraption deck enters the battlefield under their control on it.
// Each assemble asks its own sprocket.
func TestAssembleContraptionsPutsTheTopCardOntoTheChosenSprocket(t *testing.T) {
	g := newContraptionGame(t, 2, contraptionDeck(5)...)
	me := g.Seats[0]
	cards := me.ContraptionDeckCards()
	top, second := cards[len(cards)-1].InstanceID, cards[len(cards)-2].InstanceID
	before := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.AssembleContraptionsForEffect(me.ID, uuid.Nil, 2); err != nil {
			t.Fatal(err)
		}
	})
	if len(me.ContraptionDeckCards()) != 5 {
		t.Fatal("a card left the deck before the sprocket was chosen")
	}
	assembleOnto(t, g, me.ID, 2)
	got := findBattlefieldCard(g, top)
	if got == nil || got.Sprocket != 2 || got.Controller != me.ID {
		t.Fatalf("the top card is not on sprocket 2 under my control: %+v", got)
	}
	if !got.IsKnownTo(g.Seats[1].ID) {
		t.Error("an assembled Contraption is not face up")
	}
	assembleOnto(t, g, me.ID, 3)
	if got := findBattlefieldCard(g, second); got == nil || got.Sprocket != 3 {
		t.Fatalf("the second card is not on sprocket 3: %+v", got)
	}
	evs := attrEvents(g, before, EventContraptionAssembled)
	if len(evs) != 2 || evs[0].CardID != top || evs[0].Amount != 2 || evs[1].Amount != 3 || evs[0].Actor != me.ID {
		t.Fatalf("assembled events %+v", evs)
	}
	if len(me.ContraptionDeckCards()) != 3 || len(g.PendingChoices) != 0 {
		t.Errorf("deck %d pending %d after two assembles", len(me.ContraptionDeckCards()), len(g.PendingChoices))
	}
	if g.attractionEntering != uuid.Nil {
		t.Error("the entry window was left open")
	}
}

// A player with no Contraption deck, or an empty one, assembles nothing
// and is asked nothing; an assemble of more than the deck holds stops
// when it is empty.
func TestAssembleWithNoDeckAssemblesNothing(t *testing.T) {
	g := newContraptionGame(t, 1, contraptionDeck(1)...)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		if err := g.AssembleContraptionsForEffect(opp.ID, uuid.Nil, 1); err != nil {
			t.Fatal(err)
		}
	})
	if len(g.PendingChoices) != 0 {
		t.Fatal("a player with no Contraption deck was asked for a sprocket")
	}
	g.WithWriteLock(func() {
		if err := g.AssembleContraptionsForEffect(me.ID, uuid.Nil, 3); err != nil {
			t.Fatal(err)
		}
	})
	assembleOnto(t, g, me.ID, 1)
	if len(g.PendingChoices) != 0 || len(me.ContraptionDeckCards()) != 0 {
		t.Errorf("pending %d deck %d once the deck ran out", len(g.PendingChoices), len(me.ContraptionDeckCards()))
	}
}

// The crank: as the active player's precombat main phase begins, their
// crank counter moves to the next sprocket (1 first), and they choose
// which of the Contraptions on that sprocket to crank; only those are
// cranked. A Contraption on another sprocket is not offered. The counter
// wraps from 3 to 1.
func TestTheCrankIsATurnBasedActionOfThePrecombatMainPhase(t *testing.T) {
	g := newContraptionGame(t, 1, contraptionDeck(3)...)
	active := g.Seats[g.Turn.ActiveSeat]
	if active.ID != g.Seats[0].ID {
		t.Skip("seat 0 is not the starting player under this seed")
	}
	a := putContraption(g, active.ID, "A", 1)
	b := putContraption(g, active.ID, "B", 1)
	other := putContraption(g, active.ID, "Other", 2)
	before := len(g.Events)
	advanceTo(t, g, StepPrecombatMain)
	if active.CrankSprocket != 1 {
		t.Fatalf("crank counter on %d, want 1", active.CrankSprocket)
	}
	c := contraptionPending(t, g, active.ID, PendingChoiceChooseCards)
	if !slices.Contains(c.ChooseCards, a) || !slices.Contains(c.ChooseCards, b) || slices.Contains(c.ChooseCards, other) {
		t.Fatalf("crank candidates %v", c.ChooseCards)
	}
	if err := g.ResolveChooseCards(c.ID, active.ID, []uuid.UUID{b}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	evs := attrEvents(g, before, EventCrankContraption)
	if len(evs) != 1 || evs[0].CardID != b || evs[0].Actor != active.ID || evs[0].Amount != 1 {
		t.Fatalf("crank events %+v, want B only", evs)
	}
	g.WithWriteLock(func() {
		active.CrankSprocket = 3
		g.crankContraptionsForActiveSeatLocked()
	})
	if active.CrankSprocket != 1 {
		t.Errorf("the counter did not wrap from 3 to 1: %d", active.CrankSprocket)
	}
}

// Cranking is optional: a player who cranks none cranks none, and a
// player with no Contraptions on the sprocket is not asked.
func TestCrankingIsOptional(t *testing.T) {
	g := newContraptionGame(t, 1, contraptionDeck(3)...)
	me := g.Seats[0]
	putContraption(g, me.ID, "A", 1)
	before := len(g.Events)
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 0
		g.crankContraptionsForActiveSeatLocked()
	})
	c := contraptionPending(t, g, me.ID, PendingChoiceChooseCards)
	if err := g.ResolveChooseCards(c.ID, me.ID, nil); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if evs := attrEvents(g, before, EventCrankContraption); len(evs) != 0 {
		t.Fatalf("cranked %+v after choosing none", evs)
	}
	g.WithWriteLock(func() { g.crankContraptionsForActiveSeatLocked() })
	if me.CrankSprocket != 2 || len(g.PendingChoices) != 0 {
		t.Errorf("sprocket %d pending %d with nothing on sprocket 2", me.CrankSprocket, len(g.PendingChoices))
	}
	// A player who plays no Contraptions has no crank counter to move.
	opp := g.Seats[1]
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 1
		g.crankContraptionsForActiveSeatLocked()
	})
	if opp.CrankSprocket != 0 {
		t.Error("a player without Contraptions moved a crank counter")
	}
}

// The scrapheap: a Contraption card bound for a graveyard, a hand or a
// library goes to its owner's scrapheap instead, face up; exile is left
// alone; a token is not a card.
func TestTheScrapheapReplacement(t *testing.T) {
	g := newContraptionGame(t, 1)
	me, opp := g.Seats[0], g.Seats[1]
	id := putContraption(g, me.ID, "Gizmo", 1)
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			g.Battlefield.Cards[i].Controller = opp.ID
		}
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatal(err)
		}
	})
	if !slices.ContainsFunc(me.ScrapheapCards(), func(c Card) bool { return c.InstanceID == id }) {
		t.Fatalf("not in its owner's scrapheap; graveyard %v", me.Graveyard.Contains(id))
	}
	if me.Command.Contains(id) || me.Junkyard != nil || opp.Scrapheap != nil {
		t.Error("the card landed in the wrong pile")
	}
	if c := me.ScrapheapCards()[0]; !c.IsKnownTo(opp.ID) {
		t.Error("a scrapheap card is not face up")
	}
	bounced := putContraption(g, me.ID, "Gadget", 2)
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(bounced); err != nil {
			t.Fatal(err)
		}
	})
	if me.Hand.Contains(bounced) || len(me.ScrapheapCards()) != 2 {
		t.Error("a bounced Contraption did not go to the scrapheap")
	}
	exiled := putContraption(g, me.ID, "Widget", 3)
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneExile}, exiled); err != nil {
		t.Fatal(err)
	}
	if !g.Exile.Contains(exiled) {
		t.Error("an exiled Contraption was not left in exile")
	}
	tok := contraptionCard("Token Gizmo")
	tok.TypeLine = "Token Artifact — Contraption"
	tok.Owner, tok.Controller = me.ID, me.ID
	g.Battlefield.PushTop(tok)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(tok.InstanceID); err != nil {
			t.Fatal(err)
		}
	})
	if len(me.ScrapheapCards()) != 2 {
		t.Error("a token went to the scrapheap")
	}
}

// A restore point while the Contraption deck, an assembled Contraption,
// the crank counter and the scrapheap are live, and while a sprocket
// prompt is open: all of it survives capture → JSON → restore, and the
// restored table finishes the assemble.
func TestContraptionsSurviveARestore(t *testing.T) {
	g := newContraptionGame(t, 3, contraptionDeck(5)...)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		if err := g.AssembleContraptionsForEffect(me.ID, uuid.Nil, 3); err != nil {
			t.Fatal(err)
		}
	})
	assembleOnto(t, g, me.ID, 2)
	assembleOnto(t, g, me.ID, 3)
	assembled := attrEvents(g, 0, EventContraptionAssembled)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(assembled[0].CardID); err != nil {
			t.Fatal(err)
		}
		me.CrankSprocket = 2
	})
	_, restored := roundTrip(t, g)
	rme := restored.Seats[0]
	if !slices.Equal(attrNames(rme.ContraptionDeckCards()), attrNames(me.ContraptionDeckCards())) {
		t.Fatalf("deck order %v, want %v", attrNames(rme.ContraptionDeckCards()), attrNames(me.ContraptionDeckCards()))
	}
	if len(rme.ScrapheapCards()) != 1 || rme.Scrapheap.Kind != ZoneCommand || rme.CrankSprocket != 2 {
		t.Fatalf("after restore: scrapheap %v crank %d", rme.Scrapheap, rme.CrankSprocket)
	}
	live := findBattlefieldCard(restored, assembled[1].CardID)
	if live == nil || !live.ContraptionBack || live.Sprocket != 3 {
		t.Fatalf("the assembled Contraption lost its back or its sprocket: %+v", live)
	}
	top := rme.ContraptionDeck.Cards[len(rme.ContraptionDeck.Cards)-1].InstanceID
	assembleOnto(t, restored, rme.ID, 1)
	if got := findBattlefieldCard(restored, top); got == nil || got.Sprocket != 1 {
		t.Errorf("the restored table did not finish the assemble: %+v", got)
	}
	// An undo across an assemble puts the card back on top.
	snap := restored.Clone()
	restored.WithWriteLock(func() {
		if err := restored.AssembleContraptionsForEffect(rme.ID, uuid.Nil, 1); err != nil {
			t.Fatal(err)
		}
	})
	assembleOnto(t, restored, rme.ID, 1)
	restored.RestoreFrom(snap)
	if n := len(restored.Seats[0].ContraptionDeckCards()); n != 2 {
		t.Errorf("undo left %d cards in the Contraption deck, want 2", n)
	}
}

// A restart starts every Contraption card in its owner's Contraption
// deck again, the assembled one and the scrapheap's included, and the
// crank counter on no sprocket.
func TestARestartRebuildsTheContraptionDeck(t *testing.T) {
	g := newContraptionGame(t, 5, contraptionDeck(4)...)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		if err := g.AssembleContraptionsForEffect(me.ID, uuid.Nil, 2); err != nil {
			t.Fatal(err)
		}
	})
	assembleOnto(t, g, me.ID, 1)
	assembleOnto(t, g, me.ID, 2)
	assembled := attrEvents(g, 0, EventContraptionAssembled)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(assembled[0].CardID); err != nil {
			t.Fatal(err)
		}
		me.CrankSprocket = 3
	})
	g.WithWriteLock(func() { g.RestartTheGameForEffect(me.ID, uuid.Nil, nil) })
	g.SettleResolution()
	if g.RestartPending != nil || g.State != StateActive {
		t.Fatalf("the restart did not run: pending %v state %s", g.RestartPending, g.State)
	}
	nme := g.Seats[0]
	if n := len(nme.ContraptionDeckCards()); n != 4 {
		t.Fatalf("the new game's Contraption deck holds %d, want 4", n)
	}
	if nme.ScrapheapCards() != nil || nme.CrankSprocket != 0 {
		t.Errorf("the new game starts with scrapheap %d, crank %d", len(nme.ScrapheapCards()), nme.CrankSprocket)
	}
	for _, c := range nme.Library.Cards {
		if c.ContraptionBack {
			t.Errorf("%s began the new game in the library", c.Name)
		}
	}
}
