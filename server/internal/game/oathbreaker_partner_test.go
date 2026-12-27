package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// oathbreaker_partner_test.go: partner Oathbreakers (#8561, ADR 0249 §8).
// Each signature spell can be cast only while its own Oathbreaker is on
// the battlefield, the pairing follows colour identity and then the
// listed order, a blink keeps it, and a snapshot carries it.

// partnerOathbreakerTestDeck is 60 cards led by a blue and a red partner
// Oathbreaker, listed blue walker, red spell, red walker, blue spell, so
// the pairing must come from identity, not from the order.
func partnerOathbreakerTestDeck() []Card {
	card := func(name, typeLine string, colour string) Card {
		c := NewCommander(name, uuid.Nil)
		c.TypeLine = typeLine
		c.ManaCost = "{1}"
		c.ColorIdentity = []string{colour}
		if typeLine != "Instant" {
			c.StartingLoyalty = 3
		}
		return c
	}
	deck := []Card{
		card("Will Kenrith", "Legendary Planeswalker — Will", "U"),
		card("Lightning Bolt", "Instant", "R"),
		card("Rowan Kenrith", "Legendary Planeswalker — Rowan", "R"),
		card("Brainstorm", "Instant", "U"),
	}
	for i := range OathbreakerDeckSize - 4 {
		deck = append(deck, NewCard(fmt.Sprintf("Filler P %d", i+1), uuid.Nil))
	}
	return deck
}

// newPartnerOathbreakerTable is newOathbreakerTable with seat 0 on the
// partner deck.
func newPartnerOathbreakerTable(t *testing.T) *Game {
	t.Helper()
	g := NewGame()
	f := FormatOathbreaker
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Format: &f}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if _, err := g.AddPlayer("P1", partnerOathbreakerTestDeck()); err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	if _, err := g.AddPlayer("P2", oathbreakerTestDeck("2")); err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	toMainPhase(t, g)
	return g
}

func commandCardNamed(t *testing.T, p *Player, name string) Card {
	t.Helper()
	for _, c := range p.Command.Cards {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s in %s's command zone", name, p.Name)
	return Card{}
}

func TestPairSignatureSpells(t *testing.T) {
	u, r, ur := []string{"U"}, []string{"R"}, []string{"U", "R"}
	for _, tc := range []struct {
		name          string
		walkers, sigs [][]string
		want          []int
		ok            bool
	}{
		{"one", [][]string{r}, [][]string{r}, []int{0}, true},
		{"one off identity", [][]string{r}, [][]string{u}, []int{0}, false},
		{"listed order", [][]string{u, r}, [][]string{u, r}, []int{0, 1}, true},
		{"swapped by identity", [][]string{u, r}, [][]string{r, u}, []int{1, 0}, true},
		{"both fit: listed order wins", [][]string{ur, ur}, [][]string{r, u}, []int{0, 1}, true},
		{"colourless fits either", [][]string{u, r}, [][]string{nil, nil}, []int{0, 1}, true},
		{"two of one colour", [][]string{u, r}, [][]string{r, r}, nil, false},
		{"counts differ", [][]string{u, r}, [][]string{r}, nil, false},
		{"none", nil, nil, nil, false},
	} {
		got, ok := PairSignatureSpells(tc.walkers, tc.sigs)
		if ok != tc.ok || (ok && fmt.Sprint(got) != fmt.Sprint(tc.want)) {
			t.Errorf("%s: got %v %v, want %v %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// The pairing is written as the game begins: Bolt with Rowan, Brainstorm
// with Will, though they were listed the other way round. A one-Oathbreaker
// player has none.
func TestPartnerOathbreakerPairingIsStampedAtStart(t *testing.T) {
	g := newPartnerOathbreakerTable(t)
	me, them := g.Seats[0], g.Seats[1]
	will, rowan := commandCardNamed(t, me, "Will Kenrith"), commandCardNamed(t, me, "Rowan Kenrith")
	bolt, storm := commandCardNamed(t, me, "Lightning Bolt"), commandCardNamed(t, me, "Brainstorm")
	if !bolt.SignatureSpell() || !storm.SignatureSpell() {
		t.Fatal("both instants should be signature spells")
	}
	if got := me.SignatureSpellOathbreakers[bolt.InstanceID]; got != rowan.InstanceID {
		t.Errorf("Bolt paired with %v, want Rowan", got)
	}
	if got := me.SignatureSpellOathbreakers[storm.InstanceID]; got != will.InstanceID {
		t.Errorf("Brainstorm paired with %v, want Will", got)
	}
	if them.SignatureSpellOathbreakers != nil {
		t.Errorf("a one-Oathbreaker player has a pairing: %v", them.SignatureSpellOathbreakers)
	}
}

// Each signature spell needs its own Oathbreaker: with Will out, Brainstorm
// can be cast and Bolt cannot; with Rowan out too, Bolt can.
func TestPartnerSignatureSpellNeedsItsOwnOathbreaker(t *testing.T) {
	g := newPartnerOathbreakerTable(t)
	me := g.Seats[0]
	will, rowan := commandCardNamed(t, me, "Will Kenrith"), commandCardNamed(t, me, "Rowan Kenrith")
	bolt, storm := commandCardNamed(t, me, "Lightning Bolt"), commandCardNamed(t, me, "Brainstorm")
	addMana(me, 10)

	if err := g.CastSpell(me.ID, will.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast Will: %v", err)
	}
	resolveTop(t, g)
	g.WithWriteLock(func() {
		if err := g.CastGateLocked(me.ID, bolt, ZoneCommand, CastSpellParams{}); err == nil {
			t.Error("Will opened Rowan's Lightning Bolt")
		}
		if err := g.CastGateLocked(me.ID, storm, ZoneCommand, CastSpellParams{}); err != nil {
			t.Errorf("Will should open Brainstorm: %v", err)
		}
	})
	err := g.CastSpell(me.ID, bolt.InstanceID, CastSpellParams{FromZone: "command"})
	var cant *CantCastError
	if !errors.As(err, &cant) || cant.Reason != signatureSpellNoOwnOathbreaker {
		t.Fatalf("Bolt with only Will out: err = %v, want the own-Oathbreaker refusal", err)
	}

	if err := g.CastSpell(me.ID, rowan.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast Rowan: %v", err)
	}
	resolveTop(t, g)
	g.WithWriteLock(func() {
		if err := g.CastGateLocked(me.ID, bolt, ZoneCommand, CastSpellParams{}); err != nil {
			t.Errorf("Rowan should open Bolt: %v", err)
		}
	})
}

// A blinked Oathbreaker is a new object that is still the commander (CR
// 400.7, CR 903.3 by analogy), so its spell follows it.
func TestPartnerSignatureSpellFollowsABlinkedOathbreaker(t *testing.T) {
	g := newPartnerOathbreakerTable(t)
	me := g.Seats[0]
	rowan, bolt := commandCardNamed(t, me, "Rowan Kenrith"), commandCardNamed(t, me, "Lightning Bolt")
	var newID uuid.UUID
	g.WithWriteLock(func() {
		if _, err := MoveCard(me.Command, g.Battlefield, rowan.InstanceID); err != nil {
			t.Fatal(err)
		}
		g.Battlefield.Cards[len(g.Battlefield.Cards)-1].Controller = me.ID
		newID = g.resetAsNewObjectLocked(rowan.InstanceID)
	})
	if newID == uuid.Nil {
		t.Fatal("Rowan did not become a new object")
	}
	if got := me.SignatureSpellOathbreakers[bolt.InstanceID]; got != newID {
		t.Fatalf("Bolt paired with %v after the blink, want %v", got, newID)
	}
	g.WithWriteLock(func() {
		if err := g.CastGateLocked(me.ID, bolt, ZoneCommand, CastSpellParams{}); err != nil {
			t.Errorf("the blinked Rowan should still open Bolt: %v", err)
		}
	})
}

// The pairing is additive within v9 (#522): it round-trips, and a file
// without it restores to the one-Oathbreaker rule.
func TestPartnerPairingSurvivesASnapshot(t *testing.T) {
	g := newPartnerOathbreakerTable(t)
	want := g.Seats[0].SignatureSpellOathbreakers
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if got := restored.Seats[0].SignatureSpellOathbreakers; fmt.Sprint(got) != fmt.Sprint(want) || len(got) != 2 {
		t.Errorf("pairing after restore = %v, want %v", got, want)
	}
	// The other seat has none, and writes no key.
	for _, p := range snap.Seats {
		if p.Name == "P2" && p.SignatureSpellOathbreakers != nil {
			t.Errorf("P2 wrote a pairing: %v", p.SignatureSpellOathbreakers)
		}
	}
	// A file from before #8561: the key dropped.
	for i := range snap.Seats {
		snap.Seats[i].SignatureSpellOathbreakers = nil
	}
	old, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore without the key: %v", err)
	}
	if old.Seats[0].SignatureSpellOathbreakers != nil {
		t.Error("a file without the key restored a pairing")
	}
}
