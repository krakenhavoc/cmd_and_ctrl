package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_walker_test.go pins #6899: Config.BlockSavesWalkers (a block in
// front of an attacker at the bot's own planeswalker keeps loyalty, not
// life) and Config.BlockPairLeadsBest (the better half of a double
// block is declared first).

// tezzeretBoard is judged-221bc386-1428-s2 cut down: the bot on 54 with
// Tezzeret on 4 loyalty and an untapped Thopter token; Butcher of
// Malakir (5/4 flying) attacks Tezzeret, and extra attack the same
// walker.
func tezzeretBoard(t *testing.T, extra ...protocol.CardView) (protocol.GameView, string, string) {
	t.Helper()
	tez := walkerCard(cardID(1), 0, "Tezzeret the Seeker", 4)
	thopter := creature(cardID(2), 0, "Thopter", 2, 2, keywords("flying"))
	thopter.IsToken = true
	butcher := creature(cardID(900), 1, "Butcher of Malakir", 5, 4, keywords("flying"), tapped())
	butcher.AttackingTarget = tez.InstanceID
	cards := append([]protocol.CardView{tez, thopter, butcher}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(54)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(30, 1, "declare_blockers"))
	return v, thopter.InstanceID, butcher.InstanceID
}

func TestATokenChumpsToKeepMyPlaneswalker(t *testing.T) {
	v, thopter, butcher := tezzeretBoard(t)
	in := input(0, v, blockMove(t, 0, thopter, butcher), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") || !strings.Contains(d.Reason, "planeswalker") {
		t.Fatalf("chose %q (%s); want the Thopter in front of Butcher to keep Tezzeret", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockSavesWalkers = false })
	if got := chose(t, in, off); strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old no-block at 54 life", got, off.Reason)
	}
}

// A second attacker at Tezzeret that kills it alone leaves the block
// nothing to keep.
func TestNoChumpForAPlaneswalkerThatDiesAnyway(t *testing.T) {
	ape := creature(cardID(901), 1, "Ape", 4, 4, tapped())
	ape.AttackingTarget = cardID(1)
	v, thopter, butcher := tezzeretBoard(t, ape)
	in := input(0, v, blockMove(t, 0, thopter, butcher), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want no block, the Ape kills Tezzeret anyway", got, d.Reason)
	}
}

// judged-411bb216-705-s0 cut down: Y'shtola (2/4, a commander) attacks
// a seat on 31 with Witty Roastmaster (3/2) and Weftstalker Ardent (2/3)
// untapped. Together they kill her, so both halves of the double block
// score the same; Roastmaster is listed first. Ardent alone lives and
// stops the damage, Roastmaster alone dies for nothing, so Ardent goes
// first.
func TestADoubleBlockLeadsWithTheBlockerThatLives(t *testing.T) {
	yshtola := creature(cardID(900), 1, "Y'shtola, Night's Blessed", 2, 4, keywords("vigilance"), commander())
	yshtola.AttackingTarget = seatID(0).String()
	roast := creature(cardID(1), 0, "Witty Roastmaster", 3, 2)
	ardent := creature(cardID(2), 0, "Weftstalker Ardent", 2, 3)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(31)), newSeat(1), newSeat(2)},
		withBattlefield(yshtola, roast, ardent), withTurn(17, 1, "declare_blockers"))
	in := input(0, v,
		blockMove(t, 0, roast.InstanceID, yshtola.InstanceID),
		blockMove(t, 0, ardent.InstanceID, yshtola.InstanceID),
		finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, ardent.InstanceID) {
		t.Fatalf("chose %q (%s); want Weftstalker Ardent first", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockPairLeadsBest = false })
	if got := chose(t, in, off); !strings.Contains(got, roast.InstanceID) {
		t.Fatalf("knob off: chose %q (%s); want the old first-listed Roastmaster", got, off.Reason)
	}
}
