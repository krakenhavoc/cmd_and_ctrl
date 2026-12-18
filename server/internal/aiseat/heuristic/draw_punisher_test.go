package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_punisher_test.go pins #6920: a card drawn under an opponent's
// Sheoldred, the Apocalypse costs 2 life.

func sheoldred(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Sheoldred, the Apocalypse", 4, 5, keywords("deathtouch"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "An opponent loses 2 life",
		Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 2}}}
	return c
}

func drawTwo(id string) protocol.CardView {
	c := spell(id, 0, "Divination", "{2}{U}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Draws: 2}
	return c
}

func noDrawPunishers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceDrawPunishers = false
	return heuristic.NewWithConfig(cfg)
}

// TestNoDrawIntoSheoldredAtLowLife: at 4 life Divination's two cards
// cost all of it; the bot passes. The back-out casts it, as the issue
// recorded.
func TestNoDrawIntoSheoldredAtLowLife(t *testing.T) {
	d := drawTwo(cardID(1))
	board := append(manaLands(4, 0, 90), sheoldred(cardID(20), 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4), withHand(d)), newSeat(1)},
		withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, d.InstanceID, "Cast Divination")}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("at 4 life under Sheoldred the bot drew two (%s)", why)
	}
	if i, why := decideOn(t, noDrawPunishers(), v, moves...); i != 1 {
		t.Errorf("back-out: the bot passed (%s); want the draw, as before", why)
	}
}

// TestDrawUnderSheoldredCostsLife: at 30 life the draw is still cast,
// but priced below the same draw with no Sheoldred.
func TestDrawUnderSheoldredCostsLife(t *testing.T) {
	d := drawTwo(cardID(1))
	moves := []legal.Move{passMove(0), castMove(t, 0, d.InstanceID, "Cast Divination")}
	price := func(board []protocol.CardView) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(d)), newSeat(1)},
			withBattlefield(board...), withTurn(8, 0, "precombat_main"))
		return rankValue(t, heuristic.New(), input(0, v, moves...), "Cast Divination")
	}
	with := price(append(manaLands(4, 0, 90), sheoldred(cardID(20), 1)))
	without := price(append(manaLands(4, 0, 90), creature(cardID(20), 1, "Bear", 4, 5)))
	if !(with < without) {
		t.Errorf("Divination under Sheoldred %g, without %g; want it cheaper without", with, without)
	}
	mine := price(append(manaLands(4, 0, 90), sheoldred(cardID(20), 0)))
	if mine != without {
		t.Errorf("Divination under my own Sheoldred %g, want %g: only an opponent's punishes", mine, without)
	}
}
