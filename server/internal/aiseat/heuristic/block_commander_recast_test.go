package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_commander_recast_test.go pins Config.BlockChargesCommanderRecast
// (block_commander_recast.go): the bot's own commander lost in a block
// costs its recast, as an edict charges it.

// stellaUginBoard is seed 2330501's turn 14 cut down (the otc precon
// table): Ugin, the Ineffable on 1 loyalty after its −3, the bot's
// commander Stella Lee, Wild Card (3/3) untapped and cast `casts` times,
// and a 4/4 Elemental attacking Ugin. The bot is on `life`.
func stellaUginBoard(t *testing.T, casts, life int, atUgin bool) aiseat.Input {
	t.Helper()
	ugin := walkerCard(cardID(1), 0, "Ugin, the Ineffable", 1)
	ugin.TypeLine = "Legendary Planeswalker — Ugin"
	ugin.ManaCost = "{6}"
	stella := creature(cardID(999), 0, "Stella Lee, Wild Card", 3, 3, commander())
	stella.ManaCost = "{1}{U}{R}"
	elemental := creature(cardID(900), 1, "Elemental", 4, 4, tapped())
	elemental.IsToken = true
	elemental.AttackingTarget = ugin.InstanceID
	if !atUgin {
		elemental.AttackingTarget = seatID(0).String()
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withCommanderCasts(casts)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(ugin, stella, elemental), withTurn(14, 1, "declare_blockers"))
	return input(0, v, blockMove(t, 0, stella.InstanceID, elemental.InstanceID), finishBlocksMove(0))
}

func TestMyCommanderCastThreeTimesDoesNotChumpForAOneLoyaltyWalker(t *testing.T) {
	in := stellaUginBoard(t, 3, 28, true)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want Stella kept home: her recast costs {8} more", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockChargesCommanderRecast = false })
	if got := chose(t, in, off); !strings.HasPrefix(got, "Block") || !strings.Contains(off.Reason, "planeswalker") {
		t.Fatalf("switch off: chose %q (%s); want seed 2330501's chump for Ugin", got, off.Reason)
	}
}

// A chump that keeps the bot alive still pays the recast.
func TestMyCommanderStillChumpsToSurvive(t *testing.T) {
	in := stellaUginBoard(t, 3, 4, false)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want Stella in front of the lethal Elemental at 4 life", got, d.Reason)
	}
}
