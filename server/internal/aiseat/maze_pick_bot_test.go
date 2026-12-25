package aiseat_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// maze_pick_bot_test.go — #8255 through Maze of Ith's real row: the bot
// keeps its Maze from an opponent's attacker aimed at another seat, and
// uses it on one aimed at itself.
func TestHeuristicSeatMazesOnlyAnAttackerAimedAtIt(t *testing.T) {
	const mazeOracle = "38a12bd7-4394-44a8-91a0-6a4ff7fa4f71"
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	maze := effectstest.PushCatalogPermanent(g, me.ID, "Maze of Ith", "Land", mazeOracle, false).String()
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].AddKnower(me.ID)
		}
	})
	g.BumpLayerVersionForTest()
	view := protocol.ViewOfGameFor(g, me.ID.String())
	var row *protocol.ActivatedAbilityView
	for i := range view.Battlefield.Cards {
		if c := &view.Battlefield.Cards[i]; c.InstanceID == maze && len(c.ActivatedAbilities) > 0 {
			row = &c.ActivatedAbilities[0]
		}
	}
	if row == nil {
		t.Fatal("Maze of Ith crossed with no activated row")
	}
	decide := func(cfg heuristic.Config, at string) bool {
		v := view
		v.Battlefield.Cards = append([]protocol.CardView(nil), view.Battlefield.Cards...)
		atk := protocol.CardView{InstanceID: "00000000-0000-0000-0000-0000000000a1", Name: "Creeping Bloodsucker",
			TypeLine: "Creature — Vampire", Owner: them.ID.String(), Controller: them.ID.String(), Power: 5, Toughness: 5,
			KnownByYou: true, Tapped: true, AttackingTarget: at, AttackingTargetKind: "player"}
		v.Battlefield.Cards = append(v.Battlefield.Cards, atk)
		v.Turn.ActiveSeat, v.Turn.Step, v.Turn.PriorityHolder = 1, "declare_attackers", 0
		params, _ := json.Marshal(map[string]any{"source_card_id": maze, "ability_index": row.Index,
			"targets": []map[string]string{{"kind": "card", "id": atk.InstanceID}}})
		moves := []legal.Move{
			{Type: legal.TypePassPriority, Player: me.ID, Kind: legal.KindPass, Label: "Pass priority", AlwaysLegal: true},
			{Type: legal.TypeActivateAbility, Player: me.ID, Kind: legal.KindActivate, Label: "Maze of Ith: " + row.Label, Params: params},
		}
		d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), aiseat.Input{View: v, Seat: me.ID, Moves: moves})
		if err != nil {
			t.Fatal(err)
		}
		return d.Index == 1
	}
	on := heuristic.DefaultConfig()
	off := on
	off.MazeAimsAtMe = false
	elsewhere := g.Seats[2].ID.String()
	if !decide(off, elsewhere) {
		t.Fatalf("back-out kept the Maze from an attacker aimed at seat 2; this board no longer shows the problem")
	}
	if decide(on, elsewhere) {
		t.Errorf("the bot Mazed an attacker aimed at seat 2")
	}
	if !decide(on, me.ID.String()) {
		t.Errorf("the bot kept its Maze from an attacker aimed at itself")
	}
}
