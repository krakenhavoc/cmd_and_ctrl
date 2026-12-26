package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// oathbreaker_test.go: ADR 0249's engine rules, one test per rule.

// oathbreakerDeck is a 60-card Oathbreaker deck: a planeswalker
// Oathbreaker, an instant signature spell, 58 fillers.
func oathbreakerDeck(tag string) []Card {
	ob := NewCommander("Test Oathbreaker "+tag, uuid.Nil)
	ob.TypeLine = "Legendary Planeswalker — Test"
	ob.ManaCost = "{1}"
	ob.StartingLoyalty = 3
	sig := NewCommander("Test Signature "+tag, uuid.Nil)
	sig.TypeLine = "Instant"
	sig.ManaCost = "{1}"
	deck := []Card{ob, sig}
	for i := range OathbreakerDeckSize - 2 {
		deck = append(deck, NewCard(fmt.Sprintf("Filler %s %d", tag, i+1), uuid.Nil))
	}
	return deck
}

// newOathbreakerGame is a started two-seat Oathbreaker table, mulligans
// kept, seat 0 in its main phase with priority.
func newOathbreakerGame(t *testing.T) *Game {
	t.Helper()
	g := NewGame()
	f := FormatOathbreaker
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Format: &f}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range 2 {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), oathbreakerDeck(fmt.Sprint(i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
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

// commandCards is p's Oathbreaker and signature spell.
func commandCards(t *testing.T, p *Player) (ob, sig Card) {
	t.Helper()
	for _, c := range p.Command.Cards {
		if c.SignatureSpell() {
			sig = c
		} else if c.IsCommander {
			ob = c
		}
	}
	if ob.InstanceID == uuid.Nil || sig.InstanceID == uuid.Nil {
		t.Fatalf("command zone %v lacks an Oathbreaker or a signature spell", p.Command.Cards)
	}
	return ob, sig
}

func TestOathbreakerFormatRow(t *testing.T) {
	s, ok := LookupFormat(FormatOathbreaker)
	if !ok {
		t.Fatal("no oathbreaker format row")
	}
	if s.StartingLife != 20 || s.MaxSeats != MaxPlayers || !s.CommanderExpected || !s.Oathbreaker || !s.NoCommanderDamage {
		t.Errorf("spec = %+v", s)
	}
	if d := s.Deck; d.MinCards != 60 || !d.ExactCards || d.MaxCopies != 1 || d.Legality != "oathbreaker" {
		t.Errorf("deck rules = %+v", d)
	}
	if s.Matches || s.DraftOnly {
		t.Errorf("an Oathbreaker table plays no match and is chosen by hand: %+v", s)
	}
}

// ADR 0249: 20 life, and the command-zone instant is the signature spell.
func TestOathbreakerStartStampsSignatureSpellAndTwentyLife(t *testing.T) {
	g := newOathbreakerGame(t)
	for _, p := range g.Seats {
		if p.Life != OathbreakerStartingLife {
			t.Errorf("%s life = %d, want %d", p.Name, p.Life, OathbreakerStartingLife)
		}
		ob, sig := commandCards(t, p)
		if ob.IsSignatureSpell || !sig.IsSignatureSpell || !sig.IsCommander {
			t.Errorf("stamps: oathbreaker %v, signature %v", ob.IsSignatureSpell, sig.IsSignatureSpell)
		}
	}
}

// At a Commander table nothing is a signature spell.
func TestCommanderTableHasNoSignatureSpell(t *testing.T) {
	g := NewGame()
	deck := buildTestDeck("Commander 1")
	deck[0].TypeLine = "Instant"
	if _, err := g.AddPlayer("P1", deck); err != nil {
		t.Fatal(err)
	}
	if _, err := g.AddPlayer("P2", buildTestDeck("Commander 2")); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	for _, c := range g.Seats[0].Command.Cards {
		if c.IsSignatureSpell {
			t.Fatalf("%s stamped a signature spell at a Commander table", c.Name)
		}
	}
}

// ADR 0249: the signature spell is cast only while its caster controls
// their own Oathbreaker on the battlefield.
func TestSignatureSpellNeedsTheOathbreakerOnTheBattlefield(t *testing.T) {
	g := newOathbreakerGame(t)
	me := g.Seats[0]
	ob, sig := commandCards(t, me)
	addMana(me, 6)

	err := g.CastSpell(me.ID, sig.InstanceID, CastSpellParams{FromZone: "command"})
	var cant *CantCastError
	if !errors.As(err, &cant) || cant.Reason != signatureSpellNoOathbreaker {
		t.Fatalf("cast without the Oathbreaker: err = %v, want the signature-spell refusal", err)
	}
	// The gate the enumerator and the view read says the same.
	g.WithWriteLock(func() {
		if g.CastGateLocked(me.ID, sig, ZoneCommand, CastSpellParams{}) == nil {
			t.Error("CastGateLocked offers the signature spell without its Oathbreaker")
		}
	})

	if err := g.CastSpell(me.ID, ob.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast the Oathbreaker: %v", err)
	}
	resolveTop(t, g)
	if !g.Battlefield.Contains(ob.InstanceID) {
		t.Fatalf("the Oathbreaker did not resolve onto the battlefield")
	}
	if err := g.CastSpell(me.ID, sig.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("cast with the Oathbreaker out: %v", err)
	}
}

// An opponent's Oathbreaker does not let you cast your signature spell.
func TestSignatureSpellNeedsYourOwnOathbreaker(t *testing.T) {
	g := newOathbreakerGame(t)
	me, them := g.Seats[0], g.Seats[1]
	_, sig := commandCards(t, me)
	theirOB, _ := commandCards(t, them)
	g.WithWriteLock(func() {
		if _, err := MoveCard(them.Command, g.Battlefield, theirOB.InstanceID); err != nil {
			t.Fatal(err)
		}
	})
	g.WithWriteLock(func() {
		if g.CastGateLocked(me.ID, sig, ZoneCommand, CastSpellParams{}) == nil {
			t.Error("an opponent's Oathbreaker opened my signature spell")
		}
	})
}

// ADR 0249: a resolved signature spell goes back to the command zone, and
// each command-zone card pays its own tax.
func TestSignatureSpellResolvesBackToTheCommandZoneWithItsOwnTax(t *testing.T) {
	g := newOathbreakerGame(t)
	me := g.Seats[0]
	ob, sig := commandCards(t, me)
	addMana(me, 10)
	if err := g.CastSpell(me.ID, ob.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatal(err)
	}
	resolveTop(t, g)
	if err := g.CastSpell(me.ID, sig.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatal(err)
	}
	resolveTop(t, g)
	if !me.Command.Contains(sig.InstanceID) {
		t.Fatalf("the resolved signature spell is in %v, want the command zone", g.findCardZoneLocked(sig.InstanceID).Kind)
	}
	if me.Graveyard.Contains(sig.InstanceID) {
		t.Fatal("the signature spell reached the graveyard")
	}
	if me.CommanderCasts[sig.InstanceID] != 1 || me.CommanderCasts[ob.InstanceID] != 1 {
		t.Fatalf("casts = %v, want one of each", me.CommanderCasts)
	}
	g.WithWriteLock(func() {
		back := g.findCardByIDLocked(sig.InstanceID)
		if generic, _ := commanderTaxLocked(me, *back, "command"); generic != 2 {
			t.Errorf("signature spell tax = %d, want {2}", generic)
		}
	})
	// The Oathbreaker's own tax is untouched by the signature spell's cast.
	if err := g.CastSpell(me.ID, sig.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatalf("second cast: %v", err)
	}
	if me.CommanderCasts[sig.InstanceID] != 2 || me.CommanderCasts[ob.InstanceID] != 1 {
		t.Errorf("casts after a second signature spell = %v, want 2 and 1", me.CommanderCasts)
	}
}

// ADR 0249: countered, or exiled off the stack, it goes home too.
func TestSignatureSpellCounteredOrExiledGoesToTheCommandZone(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(g *Game, id uuid.UUID) error
	}{
		{"countered", func(g *Game, id uuid.UUID) error { return g.CounterTargetForEffect(id) }},
		{"exiled", func(g *Game, id uuid.UUID) error { return g.ExileSpellForEffect(id) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newOathbreakerGame(t)
			me := g.Seats[0]
			ob, sig := commandCards(t, me)
			addMana(me, 6)
			if err := g.CastSpell(me.ID, ob.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
				t.Fatal(err)
			}
			resolveTop(t, g)
			if err := g.CastSpell(me.ID, sig.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
				t.Fatal(err)
			}
			var err error
			g.WithWriteLock(func() { err = tc.do(g, sig.InstanceID) })
			if err != nil {
				t.Fatal(err)
			}
			if !me.Command.Contains(sig.InstanceID) {
				t.Fatalf("signature spell is in %v, want the command zone", g.findCardZoneLocked(sig.InstanceID).Kind)
			}
			if g.commanderReturnOpenLocked() {
				t.Error("a CR 903.9a prompt was asked for the signature spell")
			}
		})
	}
}

// The Oathbreaker itself is still asked, as a commander is.
func TestOathbreakerDiesAndIsOfferedTheCommandZone(t *testing.T) {
	g := newOathbreakerGame(t)
	me := g.Seats[0]
	ob, _ := commandCards(t, me)
	g.WithWriteLock(func() {
		if _, err := MoveCard(me.Command, g.Battlefield, ob.InstanceID); err != nil {
			t.Fatal(err)
		}
		if err := g.ExileCardForEffect(ob.InstanceID); err != nil {
			t.Fatal(err)
		}
		g.runStateChecksLocked()
	})
	if !g.Exile.Contains(ob.InstanceID) {
		t.Fatal("the Oathbreaker was not exiled")
	}
	if !g.commanderReturnOpenLocked() {
		t.Error("no CR 903.9a prompt for the Oathbreaker")
	}
}

// ADR 0249: no commander damage. 21 recorded is no loss, and combat damage
// from a commander is not tallied.
func TestOathbreakerHasNoCommanderDamage(t *testing.T) {
	g := newOathbreakerGame(t)
	them := g.Seats[1]
	ob, _ := commandCards(t, g.Seats[0])
	g.WithWriteLock(func() {
		them.CommanderDamage[ob.InstanceID] = 21
		if cause, lost := g.sbaLossCauseLocked(them, false); lost {
			t.Errorf("lost to %v at an Oathbreaker table", cause)
		}
		if g.commanderDamageCountsLocked() {
			t.Error("commander damage counts at an Oathbreaker table")
		}
	})
	c := newActiveGame(t)
	c.WithWriteLock(func() {
		if !c.commanderDamageCountsLocked() {
			t.Error("commander damage stopped counting at a Commander table")
		}
	})
}

// The snapshot carries the flag (additive within v9).
func TestSignatureSpellSurvivesASnapshot(t *testing.T) {
	g := newOathbreakerGame(t)
	_, sig := commandCards(t, g.Seats[0])
	data, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatal(err)
	}
	if r.Settings.EffectiveFormat() != FormatOathbreaker {
		t.Fatalf("format = %q", r.Settings.EffectiveFormat())
	}
	var got *Card
	r.WithWriteLock(func() { got = r.findCardByIDLocked(sig.InstanceID) })
	if got == nil || !got.SignatureSpell() {
		t.Fatalf("restored signature spell = %+v", got)
	}
}
