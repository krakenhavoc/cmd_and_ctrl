package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// arc_trail_lethal_test.go is #6848's kill-search half
// (Config.OwnSeatLast): a kill line never sends Arc Trail's damage at the
// bot's own face when a pair that reaches as far without it is offered.

func arcTrail(id string) protocol.CardView {
	c := spell(id, 0, "Arc Trail", "{1}{R}")
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 2}, {Slot: 1, Damage: 1}}}
	return c
}

func arcMove(t *testing.T, id, label string, first, second int) legal.Move {
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "targets": []map[string]any{
		{"kind": "player", "id": seatID(first).String(), "slot": 0},
		{"kind": "player", "id": seatID(second).String(), "slot": 1},
	}})
	return m
}

// M4 30422: Arc Trail and Lightning Strike kill the seat on 4. The pairs
// that hit the bot itself are listed first; the line takes the 2 at the
// seat it kills and the 1 at another opponent.
func TestArcTrailKillLineSparesTheBot(t *testing.T) {
	arc, strike := cardID(3), cardID(4)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(arcTrail(arc), lightningStrike(strike)), withLife(19)),
		newSeat(1, withLife(30)), newSeat(2, withLife(4)), newSeat(3, withLife(30))},
		withBattlefield(mountains(4, 40)...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0),
		arcMove(t, arc, "Arc Trail targeting Seat0 and Seat2", 0, 2),
		arcMove(t, arc, "Arc Trail targeting Seat2 and Seat0", 2, 0),
		arcMove(t, arc, "Arc Trail targeting Seat2 and Seat3", 2, 3),
		castMove(t, 0, strike, "Cast Lightning Strike targeting Seat2", playerTarget(2)),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want a lethal line", moves[i].Label, why)
	}
	if strings.Contains(moves[i].Label, "Seat0") {
		t.Errorf("cast %q (%s), want no Arc Trail damage at the bot", moves[i].Label, why)
	}
	off := heuristic.DefaultConfig()
	off.OwnSeatLast = false
	// judged115: with KillLineCountsCards the scorer's best-priced pair is
	// tried first and kept on a tie, which spares the bot too, so the
	// #6848 window shows only under the old tie-break.
	off.KillLineCountsCards = false
	if i, _ := decideOn(t, heuristic.NewWithConfig(off), v, moves...); !strings.Contains(moves[i].Label, "Seat0") {
		t.Errorf("with OwnSeatLast off the line cast %q; the test no longer shows #6848", moves[i].Label)
	}
}
