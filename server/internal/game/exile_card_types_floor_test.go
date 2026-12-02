package game

import (
	"testing"

	"github.com/google/uuid"
)

// exile_card_types_floor_test.go — #6084: "with four or more card types
// among them" (Nethergoyf's escape) is ExileCost.CardTypesAtLeast, read by
// the one FloorMet; the bot's pick is a minimal set of cards that each add
// a type.

func TestDistinctCardTypeCountCountsEachTypeOnce(t *testing.T) {
	cards := []Card{
		{TypeLine: "Artifact Creature — Golem"},
		{TypeLine: "Creature — Bear"},
		{TypeLine: "Legendary Enchantment"},
		{TypeLine: "Basic Land — Swamp"},
	}
	if got := DistinctCardTypeCount(cards); got != 4 {
		t.Errorf("DistinctCardTypeCount = %d, want 4 (Artifact, Creature, Enchantment, Land)", got)
	}
	if got := DistinctCardTypeCount(nil); got != 0 {
		t.Errorf("no cards: %d types", got)
	}
}

func TestCardTypesFloorMet(t *testing.T) {
	ec := &ExileCost{AnyNumber: true, From: ZoneGraveyard, CardTypesAtLeast: 4}
	three := []Card{{TypeLine: "Instant"}, {TypeLine: "Sorcery"}, {TypeLine: "Land"}, {TypeLine: "Instant"}}
	if ec.FloorMet(three) {
		t.Error("three card types met a floor of four")
	}
	if !ec.FloorMet(append(three, Card{TypeLine: "Artifact Creature"})) {
		t.Error("five card types did not meet a floor of four")
	}
	if ec.IsCollectEvidence() {
		t.Error("a card-type floor reads as collect evidence")
	}
}

func TestCheapestSufficientCardTypesPickIsMinimal(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	push := func(typeLine string) uuid.UUID {
		c := NewCard(typeLine, me.ID)
		c.TypeLine = typeLine
		me.Graveyard.PushTop(c)
		return c.InstanceID
	}
	instant := push("Instant")
	instant2 := push("Instant")
	sorcery := push("Sorcery")
	creature := push("Creature — Bear")
	artLand := push("Artifact Land")
	ec := &ExileCost{AnyNumber: true, From: ZoneGraveyard, CardTypesAtLeast: 4}
	var pay []uuid.UUID
	var ok bool
	g.ReadSnapshot(func() {
		pay, ok = g.ExileCostCheapestSufficientForEffect(me.ID, ec, []uuid.UUID{instant, instant2, sorcery, creature, artLand})
	})
	if !ok {
		t.Fatal("no payment found over five card types")
	}
	// The second Instant adds nothing and is skipped; the Bear is dropped
	// once the Artifact Land brings two types of its own.
	want := []uuid.UUID{instant, sorcery, artLand}
	if len(pay) != len(want) {
		t.Fatalf("payment %v, want %v", pay, want)
	}
	for i := range want {
		if pay[i] != want[i] {
			t.Fatalf("payment %v, want %v", pay, want)
		}
	}
	g.ReadSnapshot(func() {
		if _, ok := g.ExileCostCheapestSufficientForEffect(me.ID, ec, []uuid.UUID{instant, instant2, sorcery, creature}); ok {
			t.Error("three card types reported as sufficient")
		}
	})
}
