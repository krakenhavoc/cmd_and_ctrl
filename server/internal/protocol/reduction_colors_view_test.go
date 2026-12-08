package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// reduction_colors_view_test.go — S9-12: with Lona, Tracker of the Known
// out, a reprinted two-colour spell in its controller's hand carries
// `reduction_colors`, the colours the reduction may take off; a
// one-colour spell and a card printed too few times carry none, and the
// public copy drops it.

func TestReductionColorsAreStampedForAReprintedTwoColourSpell(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lona, Tracker of the Known", TypeLine: "Legendary Creature — Elf Ranger",
		OracleID: "405a055a-2b16-42aa-be34-4299a80d7ec5", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	hand := func(name, cost string, sets int) uuid.UUID {
		c := game.NewCard(name, me.ID)
		c.TypeLine = "Sorcery"
		c.ManaCost = cost
		c.Printed = &game.PrintedFacts{PrintingSets: sets}
		c.KnownBy = map[uuid.UUID]bool{me.ID: true}
		me.Hand.PushTop(c)
		return c.InstanceID
	}
	gold := hand("Gold Reprint", "{1}{W}{U}", 6)
	mono := hand("Mono Reprint", "{1}{G}", 6)
	fresh := hand("Fresh Gold", "{W}{U}", 2)

	v := ViewOfGameFor(g, me.ID.String())
	get := func(id uuid.UUID) []string {
		c := cardInZone(v.Seats[0].Hand, id)
		if c == nil {
			t.Fatalf("hand card %s missing", id)
		}
		return c.ReductionColors
	}
	if got := get(gold); len(got) != 2 || got[0] != "W" || got[1] != "U" {
		t.Errorf("gold reprint reduction_colors = %v, want [W U]", got)
	}
	if got := get(mono); got != nil {
		t.Errorf("a one-colour cost needs no question, got %v", got)
	}
	if got := get(fresh); got != nil {
		t.Errorf("a card printed twice is not reduced, got %v", got)
	}
}
