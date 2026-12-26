package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_ventures_test.go — #8338: a spell mode that ventures (You Find a
// Cursed Idol's "Steal Its Eyes") is priced at the room it would enter,
// and the other modes are not.

func noModeVentures() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceModeVentures = false
	return heuristic.NewWithConfig(cfg)
}

// cursedIdolCast prices casting You Find a Cursed Idol for `mode`, as the
// catalog declares it, switch on and off. No dungeon, so one venture is
// half Tomb of Annihilation's 3.5.
func cursedIdolCast(t *testing.T, mode int) (on, off float64) {
	t.Helper()
	id := cardID(20)
	c := spell(id, 0, "You Find a Cursed Idol", "{1}{G}")
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Smash It — Destroy target artifact."},
		{Label: "Lift the Curse — Destroy target enchantment."},
		{Label: "Steal Its Eyes — Create a Treasure token and venture into the dungeon.", Purpose: &protocol.PurposeView{Ventures: 1}},
	}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(4, 40)...), withTurn(5, 0, "precombat_main"))
	m := castMove(t, 0, id, "Cast You Find a Cursed Idol")
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": []int{mode}})
	moves := []legal.Move{passMove(0), m}
	return valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noModeVentures(), v, 1, moves...)
}

func TestAVentureModeIsPricedByTheRoom(t *testing.T) {
	on, off := cursedIdolCast(t, 2)
	if want := off + 0.5*3.5; on < want-0.01 || on > want+0.01 {
		t.Errorf("Steal Its Eyes scored %.2f, %.2f off; want %.2f, one venture more", on, off, want)
	}
}

func TestAModeThatDoesNotVentureAddsNothing(t *testing.T) {
	if on, off := cursedIdolCast(t, 0); on != off {
		t.Errorf("Smash It scored %.2f, %.2f off; want the same", on, off)
	}
}
