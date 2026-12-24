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
