package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestBlockRowsOnALiveView is #7637's catalog half on the wire a bot
// reads: Gray Merchant's drain is marked as an enters trigger, and
// Bloodghast's landfall says it returns the card.
func TestBlockRowsOnALiveView(t *testing.T) {
	g := newSettledTable(t, 7637)
	me, opp := g.Seats[0], g.Seats[1]
	put := func(name, oracle, types string) string {
		c := game.Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: types, Power: 2, Toughness: 1, Owner: opp.ID, Controller: opp.ID}
		c.AddKnowersAll(seatIDs(g))
		g.Battlefield.PushTop(c)
		return c.InstanceID.String()
	}
	merchant := put("Gray Merchant of Asphodel", "38f3b157-0df4-409b-89cc-086e1531cd5b", "Creature — Zombie")
	ghast := put("Bloodghast", "e97f9c2b-b41e-4f36-9245-77c0ac125647", "Creature — Vampire Spirit")
	seen := 0
	for _, c := range protocol.ViewOfGameFor(g, me.ID.String()).Battlefield.Cards {
		if c.InstanceID != merchant && c.InstanceID != ghast {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" {
				continue
			}
			seen++
			if r.Enters != (c.InstanceID == merchant) {
				t.Errorf("%s: enters is %v on %q", c.Name, r.Enters, r.Label)
			}
			if returns := r.Purpose != nil && r.Purpose.ReturnsSource == "battlefield"; returns != (c.InstanceID == ghast) {
				t.Errorf("%s: returns_source battlefield is %v on %q", c.Name, returns, r.Label)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("saw %d triggered rows, want one on each card", seen)
	}
}

// TestSpentRowsOnALiveView is #7619's: a trigger a permanent has used is
// marked spent on the battlefield, not in hand, a lasting trigger is not, and
// a face-down permanent lists no row that would say what it is.
func TestSpentRowsOnALiveView(t *testing.T) {
	g := newSettledTable(t, 7619)
	me := g.Seats[0]
	card := func(name, oracle string) game.Card {
		c := game.Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: "Creature", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
		c.AddKnowersAll(seatIDs(g))
		return c
	}
	cloud := card("Cloud of Faeries", "adc1f3b4-cce7-42c9-a208-dbab1d1924f5")
	ainok := card("Ainok Survivalist", "7a5dae5f-29ab-4996-b236-c754de8769bc")
	brigade := card("Ponyback Brigade", "8cfb5181-8ab7-484b-8821-a62c561f762f")
	ghast := card("Bloodghast", "e97f9c2b-b41e-4f36-9245-77c0ac125647")
	want := map[string]bool{cloud.InstanceID.String(): true, ainok.InstanceID.String(): true, brigade.InstanceID.String(): true, ghast.InstanceID.String(): false}
	for _, c := range []game.Card{cloud, ainok, brigade, ghast} {
		g.Battlefield.PushTop(c)
	}
	down := card("Ainok Survivalist", "7a5dae5f-29ab-4996-b236-c754de8769bc")
	down.SetFaceDown(game.FaceDownMorphed)
	g.Battlefield.PushTop(down)
	held := card("Cloud of Faeries", "adc1f3b4-cce7-42c9-a208-dbab1d1924f5")
	me.Hand.PushTop(held)
	view := protocol.ViewOfGameFor(g, me.ID.String())
	triggered := func(c protocol.CardView, spent bool) {
		t.Helper()
		n := 0
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" {
				continue
			}
			n++
			if r.Spent != spent {
				t.Errorf("%s: spent is %v on %q, want %v", c.Name, r.Spent, r.Label, spent)
			}
		}
		if n != 1 {
			t.Errorf("%s has %d triggered rows, want 1", c.Name, n)
		}
	}
	seen := 0
	for _, c := range view.Battlefield.Cards {
		if spent, ok := want[c.InstanceID]; ok {
			seen++
			triggered(c, spent)
		}
		if c.InstanceID == down.InstanceID.String() {
			seen++
			if len(c.AbilityRows) != 0 {
				t.Errorf("a face-down permanent lists %+v", c.AbilityRows)
			}
		}
	}
	for _, s := range view.Seats {
		for _, c := range s.Hand.Cards {
			if c.InstanceID == held.InstanceID.String() {
				seen++
				triggered(c, false)
			}
		}
	}
	if seen != 6 {
		t.Fatalf("saw %d of the 6 cards", seen)
	}
}
