package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shortDiscard is the bot's own discard from hand with only bf in play.
func shortDiscard(t *testing.T, off func(*heuristic.Config), bf []protocol.CardView, hand ...protocol.CardView) string {
	t.Helper()
	in := ownDiscard(t, 30, 0, hand...)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bf...)
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	cfg := heuristic.DefaultConfig()
	if off != nil {
		off(&cfg)
	}
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func swamp(id string) protocol.CardView { return basicLand(id, "Swamp", "Swamp", "{B}") }

func rwDual(id, name string) protocol.CardView {
	c := basicLand(id, name, "", "{R|W}")
	c.TypeLine = "Land"
	return c
}

// One dual land pays one pip: with a {R}/{W} land and two Swamps a
// {R}{W}{B} creature can't be cast, and the {1}{B}{B} one can.
func TestDiscardPaysEachPipFromItsOwnSource(t *testing.T) {
	gold := creature(cardID(1), 0, "Gold Bear", 3, 3)
	gold.ManaCost = "{R}{W}{B}"
	mono := creature(cardID(2), 0, "Black Bear", 3, 2)
	mono.ManaCost = "{1}{B}{B}"
	off := func(c *heuristic.Config) { c.ShortPaysPipsOnce = false }
	bf := []protocol.CardView{rwDual(cardID(10), "Spectator Seating"), swamp(cardID(11)), swamp(cardID(12))}
	if got := shortDiscard(t, off, bf, gold, mono); got != "discard Black Bear" {
		t.Fatalf("switch off: %q; the test no longer shows the difference", got)
	}
	if got := shortDiscard(t, nil, bf, gold, mono); got != "discard Gold Bear" {
		t.Errorf("%q, want the creature it can't cast", got)
	}
	// Guard: a second dual pays the other pip.
	bf = append(bf, rwDual(cardID(13), "Battlefield Forge"))
	if got := shortDiscard(t, nil, bf, gold, mono); got != "discard Black Bear" {
		t.Errorf("two duals: %q, want the smaller creature", got)
	}
}

// On three lands the only land in hand is the next land drop.
func TestForcedDiscardKeepsTheLastLand(t *testing.T) {
	bear := creature(cardID(1), 0, "Black Bear", 2, 2)
	bear.ManaCost = "{2}{B}"
	hand := []protocol.CardView{swamp(cardID(2)), bear}
	bf := []protocol.CardView{swamp(cardID(10)), swamp(cardID(11)), swamp(cardID(12))}
	off := func(c *heuristic.Config) { c.DiscardKeepsLastLand = false }
	if got := shortDiscard(t, off, bf, hand...); got != "discard Swamp" {
		t.Fatalf("switch off: %q; the test no longer shows the difference", got)
	}
	if got := shortDiscard(t, nil, bf, hand...); got != "discard Black Bear" {
		t.Errorf("%q, want the land kept", got)
	}
	// Guard: with a second land in hand one of them goes.
	if got := shortDiscard(t, nil, bf, append(hand, swamp(cardID(3)))...); got != "discard Swamp" {
		t.Errorf("two lands in hand: %q, want a Swamp", got)
	}
}
