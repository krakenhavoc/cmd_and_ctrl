package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_row_wait_test.go is #8428's Config.TapRowKeepsHeldTapRow
// (tap_row_wait.go). Seed 10520401 round 14 (data105): in its own upkeep
// the bot tapped Endbringer for its free 1-damage ping while the same
// Endbringer's {C}, {T} row, worth three times as much, waited for the
// main phase.

// twoRowPinger is a creature of the bot's with a free "{T}: 1 damage" row
// and a "{2}, {T}: 4 damage" row, both at any target.
func twoRowPinger(id string) protocol.CardView {
	c := creature(id, 0, "Endbringer", 5, 5)
	c.ManaCost = "{5}{C}"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{
			Index: 0, Ref: "own:0", Label: "{T}: This creature deals 1 damage to any target.", TapCost: true,
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}},
		},
		{
			Index: 1, Ref: "own:1", Label: "{2}, {T}: This creature deals 4 damage to any target.", TapCost: true, ManaCost: "{2}",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 4}}},
		},
	}
	return c
}

func pingerRow(t *testing.T, src protocol.CardView, row, seat int) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label:  src.Name + ": " + src.ActivatedAbilities[row].Label + " targeting heuristic1",
		Source: uuid.MustParse(src.InstanceID),
		Params: mustJSON(t, map[string]any{
			"source_card_id": src.InstanceID, "ability_index": row,
			"targets": []map[string]any{{"kind": "player", "id": seatID(seat).String(), "slot": 0}},
		}),
	}
}

// pingerUpkeep is the bot's own upkeep of turn 8 with the pinger, four
// lands, and an opponent at 6 life that either row may hit.
func pingerUpkeep(t *testing.T, step string) aiseat.Input {
	t.Helper()
	src := twoRowPinger(cardID(1))
	bf := append([]protocol.CardView{src}, manaLands(4, 0, 40)...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(6)), newSeat(2)},
		withBattlefield(bf...), withTurn(8, 0, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), pingerRow(t, src, 0, 1), pingerRow(t, src, 1, 1))
}

func TestTapRowWaitsForTheBetterRowOfItsSource(t *testing.T) {
	in := pingerUpkeep(t, "upkeep")
	off := withConfig(func(c *heuristic.Config) { c.TapRowKeepsHeldTapRow = false })
	if d := decide(t, off, in); !strings.Contains(chose(t, in, d), "1 damage") {
		t.Fatalf("with TapRowKeepsHeldTapRow off chose %q (%q); the test no longer shows the miss", chose(t, in, d), d.Reason)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "4 damage") {
		t.Errorf("upkeep: chose %q (%q), want to pass for the 4-damage row", got, d.Reason)
	}
	// In the main phase nothing waits: the better row is taken.
	main := pingerUpkeep(t, "precombat_main")
	if got := chose(t, main, decide(t, heuristic.New(), main)); !strings.Contains(got, "4 damage") {
		t.Errorf("main phase: chose %q, want the 4-damage row", got)
	}
}
