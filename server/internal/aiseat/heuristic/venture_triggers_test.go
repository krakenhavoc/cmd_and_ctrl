package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_triggers_test.go — #8338's triggered half: a creature whose
// attack, hit or death ventures is priced with the ventures it makes.

func noVentureTriggers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceVentureTriggers = false
	return heuristic.NewWithConfig(cfg)
}

// venturerCast prices casting a 2/1 for {1}{W} whose triggered row
// ventures once per firing of fires, switch on and off.
func venturerCast(t *testing.T, fires string, opts ...seatOpt) (on, off float64) {
	t.Helper()
	c := creature(cardID(1), 0, "Venturer", 2, 1)
	c.ManaCost = "{1}{W}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: fires, Ventures: 1}}}
	me := append([]seatOpt{withHand(c)}, opts...)
	v := newView([]protocol.PlayerView{newSeat(0, me...), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(4, 40)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, c.InstanceID, "Cast Venturer")}
	return valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noVentureTriggers(), v, 1, moves...)
}

// Triumphant Adventurer and Yuan-Ti Malison: no dungeon, so each venture
// is half Tomb of Annihilation's 3.5, over the window's expected attacks
// (two turns, combat damage on half of them: one firing).
func TestAttackVenturerIsPricedByTheRoom(t *testing.T) {
	for _, fires := range []string{"self_attacks", "combat_damage_to_player"} {
		on, off := venturerCast(t, fires)
		if want := off + 0.5*3.5; on < want-0.01 || on > want+0.01 {
			t.Errorf("%s: the cast scored %.2f, %.2f off; want %.2f, the body and one venture", fires, on, off, want)
		}
	}
}

// Clattering Skeletons: its one death venture at half.
func TestDeathVenturerIsPricedAtHalfAVenture(t *testing.T) {
	on, off := venturerCast(t, "self_dies")
	if want := off + 0.5*0.5*3.5; on < want-0.01 || on > want+0.01 {
		t.Errorf("the cast scored %.2f, %.2f off; want %.2f, the body and half a venture", on, off, want)
	}
}

// A row of another frequency prices no venture.
func TestOtherVentureRowAddsNothing(t *testing.T) {
	if on, off := venturerCast(t, "your_end_step"); on != off {
		t.Errorf("an end-step row scored %.2f, %.2f off; want the same", on, off)
	}
}
