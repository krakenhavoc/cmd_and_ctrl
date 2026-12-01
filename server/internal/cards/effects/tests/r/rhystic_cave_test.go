package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rhystic_cave_test.go — S82 seam "rhystic-mana-ability" (#5458, #5617):
// Rhystic Cave's mana ability with an "unless any player pays {1}" offer.

const rhysticCaveOracle = "609fbc2c-514a-4feb-aaad-b9e6dcfd335c"

func rhysticCave(t *testing.T, g *game.Game, owner uuid.UUID) uuid.UUID {
	t.Helper()
	return effectstest.PushCatalogPermanent(g, owner, "Rhystic Cave", "Land", rhysticCaveOracle, false)
}

func rhysticMain(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { me.ManaPool = nil; opp.ManaPool = nil })
	return g, me, opp
}

// Everyone declines: the chosen colour is added.
func TestRhysticCaveAddsTheColorWhenNobodyPays(t *testing.T) {
	g, me, _ := rhysticMain(t)
	cave := rhysticCave(t, g, me.ID)
	if err := g.ActivateManaAbility(me.ID, cave, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.AnswerColor(t, g, me.ID, "R")
	if len(effectstest.SortedPool(me)) != 0 {
		t.Fatal("the mana was added before the offer was answered")
	}
	rhysticAnswerAll(t, g, uuid.Nil)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "R" {
		t.Fatalf("pool %v, want {R}", got)
	}
}

// A player pays {1}: no mana is added, and the payer's {1} is spent.
func TestRhysticCaveAddsNothingWhenAPlayerPays(t *testing.T) {
	g, me, opp := rhysticMain(t)
	cave := rhysticCave(t, g, me.ID)
	if err := g.ActivateManaAbility(me.ID, cave, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceColor) != nil {
		t.Fatal("asked for a colour named with the activation")
	}
	effectstest.FloatForTest(g, opp, "C")
	rhysticAnswerAll(t, g, opp.ID)
	if got := effectstest.SortedPool(me); len(got) != 0 {
		t.Fatalf("pool %v, want nothing: the opponent paid", got)
	}
	if got := effectstest.SortedPool(opp); len(got) != 0 {
		t.Fatalf("the payer's pool %v, want the {1} spent", got)
	}
	if !effectstest.FindBattlefieldCardForTest(g, cave).Tapped {
		t.Fatal("the Cave untapped: its {T} was paid")
	}
}

// "Activate only as an instant": not while its controller is answering a
// prompt — the middle of a payment — and the table waiting on the offer
// is a restore point.
func TestRhysticCaveIsActivatedOnlyAsAnInstant(t *testing.T) {
	g, me, _ := rhysticMain(t)
	cave := rhysticCave(t, g, me.ID)
	other := rhysticCave(t, g, me.ID)
	if err := g.ActivateManaAbility(me.ID, cave, 0, game.ManaAbilityParams{Colors: []string{"U"}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if err := g.ActivateManaAbility(me.ID, other, 0, game.ManaAbilityParams{Colors: []string{"U"}}); err == nil {
		t.Fatal("activated while its controller owes an answer")
	}
	snap := g.CaptureSnapshot()
	if !snap.Restorable() {
		t.Fatalf("the open offer is not a restore point: %+v", snap.Continuations)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	rme := r.Seats[0]
	rhysticAnswerAll(t, r, uuid.Nil)
	if got := effectstest.SortedPool(rme); len(got) != 1 || got[0] != "U" {
		t.Fatalf("restored pool %v, want {U}", got)
	}
}

// The auto-tapper never plans it: a {1} spell with only the Cave to pay
// is refused.
func TestRhysticCaveIsNeverAutoTapped(t *testing.T) {
	g, me, _ := rhysticMain(t)
	rhysticCave(t, g, me.ID)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Ornithopter", TypeLine: "Artifact Creature — Thopter",
		ManaCost: "{1}", Power: 0, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the auto-tapper paid with Rhystic Cave")
	}
}

// rhysticAnswerAll answers the offer seat by seat, in the order it is
// asked: `payer` pays, everyone else declines. It fails when the offer
// asks a seat after the payer.
func rhysticAnswerAll(t *testing.T, g *game.Game, payer uuid.UUID) {
	t.Helper()
	paid := false
	for i := 0; i < 8; i++ {
		c := effectstest.PendingOfKind(g, game.PendingChoicePayUnless)
		if c == nil {
			return
		}
		if paid {
			t.Fatal("a seat was asked after a player paid")
		}
		pay := c.Chooser == payer
		if err := g.ResolvePayUnless(c.ID, c.Chooser, pay); err != nil {
			t.Fatalf("ResolvePayUnless: %v", err)
		}
		paid = pay
	}
	t.Fatal("the offer never ended")
}
