package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// menace_blocks_test.go is #6610's Config.MenaceBlocks, cut down from
// judged-2f7be6bc-1300-s2: a seat at 4 with one untapped 2/2, and the bot's
// menace 5/4, a 4/4 and a 0/1. One blocker cannot block the menace
// attacker (CR 702.111b), so it alone is lethal and goes first.
func TestAMenaceAttackerPastOneBlockerIsTheKill(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Plant", 0, 1),
		creature(cardID(2), 0, "Noxious Gearhulk", 5, 4, keywords("menace")),
		creature(cardID(3), 0, "Elemental", 4, 4),
		creature(cardID(10), 1, "Archivist", 2, 2),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(4)), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(25, 0, "declare_attackers"))
	in := input(0, v, everySeatAttack(t, cardID(1), cardID(2), cardID(3))...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, cardID(2)) || !strings.Contains(got, "Seat1 ") {
		t.Fatalf("decided %q (%s); want the menace attacker at the seat on 4", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.MenaceBlocks = false })
	if got := chose(t, in, off); strings.Contains(got, cardID(2)) {
		t.Fatalf("knob off: decided %q (%s); the test no longer shows the difference", got, off.Reason)
	}
}
