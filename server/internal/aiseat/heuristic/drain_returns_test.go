package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_returns_test.go — #7737 (Config.DrainCountsReturns): the
// judged-ef0fdf40-1387-s3 window in small. Teysa, Carrion Feeder,
// Reveillark and a drain payoff are on the battlefield; Blood Artist,
// Cruel Celebrant and a vanilla 2/2 are in the graveyard.

func reveillark(id string) protocol.CardView {
	c := creature(id, 0, "Reveillark", 4, 3)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return up to two small creature cards",
		Purpose: &protocol.PurposeView{Fires: "self_leaves", GraveyardReturn: &protocol.GraveyardReturnView{Kind: "creature", Cards: 2, MaxPower: 2}}}}
	return c
}

func larkWindow(t *testing.T, life int, graveyard ...protocol.CardView) (protocol.GameView, []legal.Move) {
	board := append(swamps(1, 40), teysa(cardID(30)), feeder(cardID(3), 0), reveillark(cardID(10)),
		drainer(cardID(11), 0, "Mirkwood Bats", 1, 0))
	me := newSeat(0)
	me.Graveyard = protocol.ZoneView{Kind: "graveyard", Owner: me.ID, Count: len(graveyard), Cards: graveyard}
	v := newView([]protocol.PlayerView{me, newSeat(1, withLife(life)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Mirkwood Bats", cardID(11)),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Reveillark", cardID(10)),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Teysa Karlov", cardID(30)),
	}
	return v, moves
}

func larkGraveyard() []protocol.CardView {
	return []protocol.CardView{
		drainer(cardID(20), 0, "Blood Artist", 0, 1),
		drainer(cardID(21), 0, "Cruel Celebrant", 1, 0),
		creature(cardID(22), 0, "Grizzly Bears", 2, 2),
		creature(cardID(23), 0, "Big Giant", 5, 5),
	}
}

func TestDrainCountsReturnsSacrificesTheLark(t *testing.T) {
	v, moves := larkWindow(t, 20, larkGraveyard()...)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "drain kill") {
		t.Fatalf("chose %q (%s), want Reveillark sacrificed for the drain", moves[i].Label, why)
	}
	off := withoutConfig(func(c *heuristic.Config) { c.DrainCountsReturns = false })
	if _, why := decideOn(t, off, v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("switch off: the returns are not counted: %s", why)
	}
}

func TestDrainCountsReturnsGuards(t *testing.T) {
	// One life out of reach.
	v, moves := larkWindow(t, 21, larkGraveyard()...)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("a seat one life out of reach: no kill, got %s", why)
	}
	// No drain creature in the graveyard: the Lark brings back fodder,
	// and the Giant is too big to return.
	v, moves = larkWindow(t, 12, creature(cardID(22), 0, "Grizzly Bears", 2, 2), creature(cardID(23), 0, "Big Giant", 5, 5))
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("no drain creature in the graveyard: no kill, got %s", why)
	}
}

func TestDrainCountsReturnsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().DrainCountsReturns || heuristic.BaselineConfig().DrainCountsReturns {
		t.Error("DrainCountsReturns should be on in DefaultConfig and off in BaselineConfig")
	}
}
