package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_sweep_loot_test.go is #6767's Config.PlanSweepBeforeLoot: with the
// mana for both, a sweep goes before the draw that may discard it.

// lootBoard is Faithless Looting (or an instant Frantic Search) and
// Damnation in hand with `rest`, over n lands that make {B} or {R}, with
// two opposing creatures worth the sweep.
func lootBoard(t *testing.T, n int, loot protocol.CardView, rest ...protocol.CardView) aiseat.Input {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Damnation", "{2}{B}{B}", &protocol.PurposeView{
		Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	bf := []protocol.CardView{creature(cardID(40), 1, "Wurm", 6, 6), creature(cardID(41), 1, "Baloth", 5, 5)}
	for i := 0; i < n; i++ {
		bf = append(bf, planSwamp(cardID(100+i)))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(append([]protocol.CardView{wipe, loot}, rest...)...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0),
		stampedCast(t, wipe.InstanceID, "Cast Damnation", "{2}{B}{B}"),
		stampedCast(t, loot.InstanceID, "Cast "+loot.Name, loot.ManaCost))
}

func looting() protocol.CardView {
	return sorcery(cardID(2), 0, "Faithless Looting", "{B}", &protocol.PurposeView{Draws: 2, Discards: 2})
}

func planOf(t *testing.T, in aiseat.Input, on bool) []string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.PlanSweepBeforeLoot = on
	d, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{moveLabel(in, d)}
	for _, m := range tr.Plan {
		out = append(out, m.Label)
	}
	return out
}

func TestTheSweepGoesBeforeTheLootThatMayDiscardIt(t *testing.T) {
	big := creature(cardID(3), 0, "Titan", 7, 7, withCost("{5}{B}{B}{B}"))
	for _, loot := range []protocol.CardView{looting(), franticSearch(cardID(2))} {
		if loot.Name == "Frantic Search" {
			loot.ManaCost = "{2}{B}"
		}
		in := lootBoard(t, 7, loot, big)
		off := planOf(t, in, false)
		t.Logf("%s off: %v", loot.Name, off)
		if loot.Name == "Faithless Looting" && (off[0] != "Cast Faithless Looting" || len(off) != 3) {
			t.Fatalf("with the switch off: %v; this board no longer shows the problem", off)
		}
		if on := planOf(t, in, true); on[0] != "Cast Damnation" || len(on) != len(off) {
			t.Errorf("%s: chose and planned %v, want Damnation first of the same plan (%v)", loot.Name, on, off)
		}
	}
}

// Two spare lands are what the Looting throws away, so it goes first and
// the bot sees two cards before it sweeps.
func TestTheLootStaysFirstWithCheaperCardsToDiscard(t *testing.T) {
	in := lootBoard(t, 10, looting(), planSwamp(cardID(3)), planSwamp(cardID(4)))
	on, off := planOf(t, in, true), planOf(t, in, false)
	if on[0] != "Cast Faithless Looting" || off[0] != on[0] {
		t.Errorf("with two spare lands to discard: %v with the switch, %v without; want the Looting first", on, off)
	}
}
