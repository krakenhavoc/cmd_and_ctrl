package aiseat_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_land_bot_test.go: #7260 through the real Copy Land, the real wire
// and the real enumerator. Forests are first on the battlefield, the hand
// holds Arcane Denial, and an opponent has an Island and an Urza's Tower.
func TestHeuristicCopyLandReadsTheRealLands(t *testing.T) {
	flat := heuristic.DefaultConfig()
	flat.PriceCopiedLand = false
	for _, tc := range []struct {
		name  string
		pol   aiseat.Policy
		tron  bool
		wants string
	}{
		{"the blue source", heuristic.New(), false, "Island"},
		{"the Tower that completes Tron", heuristic.New(), true, "Urza's Tower"},
		{"PriceCopiedLand off", heuristic.NewWithConfig(flat), false, "Forest"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 7260)
			advanceToStep(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := otherSeat(g, me)
			card := func(p *game.Player, name, typeLine, cost, oracle string) game.Card {
				c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle, Owner: p.ID, Controller: p.ID}
				c.AddKnowersAll(seatIDs(g))
				return c
			}
			names := map[string]string{}
			land := func(p *game.Player, name, typeLine, oracle string) {
				c := card(p, name, typeLine, "", oracle)
				names[c.InstanceID.String()] = name
				g.Battlefield.PushTop(c)
			}
			for i := 0; i < 5; i++ {
				land(me, "Forest", "Basic Land — Forest", "")
			}
			if tc.tron {
				land(me, "Urza's Mine", "Land — Urza's Mine", "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0")
				land(me, "Urza's Power Plant", "Land — Urza's Power-Plant", "e11966cd-2ee3-4df4-b099-abf42dcdf0db")
			}
			land(opp, "Island", "Basic Land — Island", "")
			land(opp, "Urza's Tower", "Land — Urza's Tower", "32fbb638-ab14-4e8b-a07a-d4c44e3496f2")

			copyLand := card(me, "Copy Land", "Enchantment", "{2}{U}", "caa208bd-92e9-40ec-95c0-86e89d4facbb")
			me.Hand.Cards = nil
			me.Hand.PushTop(card(me, "Arcane Denial", "Instant", "{1}{U}", ""))
			me.Hand.PushTop(copyLand)
			if err := g.CastSpell(me.ID, copyLand.InstanceID, game.CastSpellParams{}); err != nil {
				t.Fatalf("cast Copy Land: %v", err)
			}
			for i := 0; i < 16 && !owesChoice(g, me.ID); i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatalf("PassPriority: %v", err)
				}
			}
			moves := legal.EnumerateFor(g, me.ID)
			d, err := tc.pol.Decide(context.Background(), aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves})
			if err != nil {
				t.Fatal(err)
			}
			var p struct {
				CardIDs []string `json:"card_ids"`
			}
			if err := json.Unmarshal(moves[d.Index].Params, &p); err != nil {
				t.Fatalf("params %s: %v", moves[d.Index].Params, err)
			}
			if len(p.CardIDs) != 1 || names[p.CardIDs[0]] != tc.wants {
				t.Errorf("answered %q (%s), want %s", moves[d.Index].Label, d.Reason, tc.wants)
			}
		})
	}
}
