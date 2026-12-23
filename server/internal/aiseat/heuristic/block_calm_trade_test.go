package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_calm_trade_test.go pins Config.BlockCalmTrade (#7502) on
// judged-cb763da2-1393-s0's board: a 4/3 facing a 5/5 and a 3/2.

func TestAChumpGivesWayToATradeTheLifeDoesNotNeed(t *testing.T) {
	const big, small = 20, 21
	board := func(life int, more ...protocol.CardView) (string, string, string) {
		t.Helper()
		atks := []protocol.CardView{
			creature(cardID(big), 1, "Golgari Signet", 5, 5, attacking(0)),
			creature(cardID(small), 1, "Lawless Broker", 3, 2, attacking(0)),
		}
		mine := []protocol.CardView{creature(cardID(1), 0, "The Third Doctor", 4, 3)}
		in := blockBoard(t, newSeat(0, withLife(life)), mine, atks)
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, more...)
		on, why := blockedOn(t, in, nil)
		off, _ := blockedOn(t, in, func(c *heuristic.Config) { c.BlockCalmTrade = false })
		return on, off, why
	}
	is := func(got string, n int) bool { return strings.Contains(got, cardID(n)) }

	// 12 life: 7 after the trade against a 5-power swing.
	on, off, why := board(12)
	if !is(on, small) {
		t.Errorf("12 life: blocked %q (%s), want the trade with the 3/2", on, why)
	}
	if !is(off, big) {
		t.Errorf("switch off: blocked %q; the test no longer shows the difference", off)
	}
	// 9 life: 4 after the trade, and the 5/5 kills next turn.
	if on, _, why := board(9); !is(on, big) {
		t.Errorf("9 life: blocked %q (%s), want the chump", on, why)
	}
	// The attacker's untapped 4/4 at home makes the next swing 9.
	if on, _, why := board(12, creature(cardID(30), 1, "Ogre", 4, 4)); !is(on, big) {
		t.Errorf("a 4/4 at home: blocked %q (%s), want the chump", on, why)
	}
}

// A 1/1 token's death does not buy four more damage.
func TestAChumpIsKeptOverATokensDeath(t *testing.T) {
	token := creature(cardID(21), 1, "Rat", 1, 1, attacking(0))
	token.IsToken = true
	atks := []protocol.CardView{creature(cardID(20), 1, "Ogre", 5, 5, attacking(0)), token}
	in := blockBoard(t, newSeat(0, withLife(12)), []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 1)}, atks)
	on, why := blockedOn(t, in, nil)
	off, _ := blockedOn(t, in, func(c *heuristic.Config) { c.BlockCalmTrade = false })
	if on != off {
		t.Errorf("blocked %q (%s), want the same block as with the switch off, %q", on, why, off)
	}
}
