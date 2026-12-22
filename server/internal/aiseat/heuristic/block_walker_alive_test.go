package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_walker_alive_test.go pins #7139: Config.BlockKeepsWalkerAlive (a
// block that keeps the bot's planeswalker on the battlefield keeps all
// of it, not a linear share of its loyalty).

// mirkoBoard is judged-ff83211e-1056-s1's shape: the bot on 43 with
// Tezzeret on loyalty and Mirko (1/3 flying, vigilance) untapped. A
// big attacker of the given power and Archmage Emeritus (2/2) attack
// Tezzeret; Deekah (3/3) attacks the bot. Their controller holds three
// cards and two untapped lands, so a block on a 2/2 risks a pump. Mirko
// blocks the Archmage and lives.
func mirkoBoard(t *testing.T, loyalty, big int) aiseat.Input {
	t.Helper()
	tez := walkerCard(cardID(1), 0, "Tezzeret, Betrayer of Flesh", loyalty)
	mirko := creature(cardID(2), 0, "Mirko, Obsessive Theorist", 1, 3, keywords("flying", "vigilance"), commander())
	veyran := creature(cardID(900), 1, "Veyran, Voice of Duality", big, big, tapped(), commander())
	veyran.AttackingTarget = tez.InstanceID
	archmage := creature(cardID(901), 1, "Archmage Emeritus", 2, 2, tapped())
	archmage.AttackingTarget = tez.InstanceID
	deekah := creature(cardID(902), 1, "Deekah, Fractal Theorist", 3, 3, tapped())
	deekah.AttackingTarget = seatID(0).String()
	cards := []protocol.CardView{tez, mirko, veyran, archmage, deekah,
		land(cardID(903), 1), land(cardID(904), 1)}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(43)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(24, 1, "declare_blockers"))
	in := input(0, v,
		blockMove(t, 0, mirko.InstanceID, veyran.InstanceID),
		blockMove(t, 0, mirko.InstanceID, archmage.InstanceID),
		blockMove(t, 0, mirko.InstanceID, deekah.InstanceID),
		finishBlocksMove(0))
	return in
}

// archmageBlock is mirkoBoard's move blocking the Archmage with Mirko.
const archmageBlock = 1

// Tezzeret on 10 against 9 + 2: the block keeps one counter, a tenth of
// his loyalty, but it keeps him on the battlefield.
func TestABlockThatKeepsMyPlaneswalkerAliveIsDeclared(t *testing.T) {
	in := mirkoBoard(t, 10, 9)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); d.Index != archmageBlock {
		t.Fatalf("chose %q (%s); want Mirko on the Archmage to keep Tezzeret on 1", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockKeepsWalkerAlive = false })
	if got := chose(t, in, off); off.Index == archmageBlock {
		t.Fatalf("knob off: chose %q (%s); want anything but the Archmage block, a tenth of Tezzeret", got, off.Reason)
	}
}

// Tezzeret on 15 against 9 + 2 lives either way: the block keeps two
// counters and no more, and the switch changes nothing.
func TestAWalkerThatLivesAnywayIsPricedByItsLoyalty(t *testing.T) {
	in := mirkoBoard(t, 15, 9)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockKeepsWalkerAlive = false })
	if a, b := chose(t, in, on), chose(t, in, off); a != b {
		t.Fatalf("on chose %q (%s), off chose %q (%s); want the same block when Tezzeret lives anyway", a, on.Reason, b, off.Reason)
	}
}
