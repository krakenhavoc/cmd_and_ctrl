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

// combat_removal_pick_bot_test.go — #8302 through Labyrinth of Skophos's
// real row: the bot keeps its Labyrinth from an opponent's attacker aimed
// at another seat, and uses it on one aimed at itself.
func TestHeuristicSeatLabyrinthsOnlyAnAttackerAimedAtIt(t *testing.T) {
	const labyrinthOracle = "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8"
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	lab := effectstest.PushCatalogPermanent(g, me.ID, "Labyrinth of Skophos", "Land", labyrinthOracle, false).String()
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].AddKnower(me.ID)
		}
	})
	g.BumpLayerVersionForTest()
	view := protocol.ViewOfGameFor(g, me.ID.String())
	var row *protocol.ActivatedAbilityView
	for i := range view.Battlefield.Cards {
		if c := &view.Battlefield.Cards[i]; c.InstanceID == lab && len(c.ActivatedAbilities) > 0 {
			row = &c.ActivatedAbilities[0]
		}
	}
	if row == nil {
		t.Fatal("Labyrinth of Skophos crossed with no activated row")
	}
	decide := func(cfg heuristic.Config, at string) bool {
		v := view
		v.Battlefield.Cards = append([]protocol.CardView(nil), view.Battlefield.Cards...)
		atk := protocol.CardView{InstanceID: "00000000-0000-0000-0000-0000000000a1", Name: "Nighthawk Scavenger",
			TypeLine: "Creature — Vampire Rogue", Owner: them.ID.String(), Controller: them.ID.String(), Power: 6, Toughness: 3,
			KnownByYou: true, Tapped: true, AttackingTarget: at, AttackingTargetKind: "player"}
		v.Battlefield.Cards = append(v.Battlefield.Cards, atk)
		v.Turn.ActiveSeat, v.Turn.Step, v.Turn.PriorityHolder = 1, "declare_attackers", 0
		params, _ := json.Marshal(map[string]any{"source_card_id": lab, "ability_index": row.Index,
			"targets": []map[string]string{{"kind": "card", "id": atk.InstanceID}}})
		moves := []legal.Move{
			{Type: legal.TypePassPriority, Player: me.ID, Kind: legal.KindPass, Label: "Pass priority", AlwaysLegal: true},
			{Type: legal.TypeActivateAbility, Player: me.ID, Kind: legal.KindActivate, Label: "Labyrinth of Skophos: " + row.Label, Params: params},
		}
		d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), aiseat.Input{View: v, Seat: me.ID, Moves: moves})
		if err != nil {
			t.Fatal(err)
		}
		return d.Index == 1
	}
	on := heuristic.DefaultConfig()
	off := on
	off.CombatRemovalAimsAtMe = false
	elsewhere := g.Seats[2].ID.String()
	if !decide(off, elsewhere) {
		t.Fatalf("back-out kept the Labyrinth from an attacker aimed at seat 2; this board no longer shows the problem")
	}
	if decide(on, elsewhere) {
		t.Errorf("the bot took an attacker aimed at seat 2 out of combat")
	}
	if !decide(on, me.ID.String()) {
		t.Errorf("the bot kept its Labyrinth from an attacker aimed at itself")
	}
}
