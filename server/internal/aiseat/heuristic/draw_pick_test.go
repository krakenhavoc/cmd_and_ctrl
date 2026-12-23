package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_pick_test.go is Config.PricePlayerDrawPicks (#7472, judged45): an
// undeclared "target player draws" pick goes to the bot, unless the draw
// or the life it costs makes an opponent lose.

// drawPickHarm is today's heuristic with the switch off, as the arena's
// `heuristic-drawpickharm` seats it.
func drawPickHarm() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PricePlayerDrawPicks = false
	return heuristic.NewWithConfig(cfg)
}

// drawPickBoard is a pick_target for `key`'s "target player" with the
// bot (seat 0) and the last opponent (seat 1, the leader with a Ghalta),
// at the given lives and libraries.
func drawPickBoard(key string, myLife, myLibrary, oppLife, oppLibrary int) protocol.GameView {
	src := creature(cardID(2), 0, "Source", 1, 1)
	ch := protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "target player",
		SharedTargetKey: "x|triggered|0|" + key + "|step0", PickTarget: &protocol.LegalTargetsView{}}
	me := newSeat(0, withLife(myLife))
	me.Library.Count = myLibrary
	opp := newSeat(1, withLife(oppLife))
	opp.Library.Count = oppLibrary
	return newView([]protocol.PlayerView{me, opp},
		withBattlefield(src, creature(cardID(20), 1, "Ghalta", 12, 12)), withTurn(9, 0, "precombat_main"), withChoice(ch))
}

const (
	direUndercurrentsKey = "Dire Undercurrents — you may have target player draw a card"
	bloodgiftKey         = "Bloodgift Demon — target player draws a card and loses 1 life"
	cerebralVortexKey    = "Cerebral Vortex — target player draws two cards, then deals damage to that player equal to the number of cards that player has drawn this turn"
)

// judged-ee95b865-1798-s2: Dire Undercurrents' draw went to heuristic1,
// the last opponent, with 15 cards in the bot's library.
func TestDireUndercurrentsDrawsTheBot(t *testing.T) {
	v := drawPickBoard(direUndercurrentsKey, 19, 15, 30, 20)
	moves := playerPickMoves(t, 0, 1)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Fatalf("picked %d (%s), want the bot's own draw", i, why)
	}
	if i, why := decideOn(t, drawPickHarm(), v, moves...); i != 1 {
		t.Errorf("with the switch off picked %d (%s), want the opponent it picked in judged45", i, why)
	}
}

// An opponent with no library loses when it draws (CR 704.5b), and one
// at 1 life loses to Bloodgift Demon's life loss (CR 704.5a).
func TestADrawThatKillsGoesToTheOpponent(t *testing.T) {
	moves := playerPickMoves(t, 0, 1)
	if i, why := decideOn(t, heuristic.New(), drawPickBoard(direUndercurrentsKey, 19, 15, 30, 0), moves...); i != 1 {
		t.Errorf("empty library: picked %d (%s), want the opponent who decks", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), drawPickBoard(bloodgiftKey, 19, 15, 1, 20), moves...); i != 1 {
		t.Errorf("opponent at 1: picked %d (%s), want the opponent the life loss kills", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), drawPickBoard(bloodgiftKey, 19, 15, 30, 20), moves...); i != 0 {
		t.Errorf("Bloodgift Demon at 19 life: picked %d (%s), want the bot's own card", i, why)
	}
}

// The bot never draws itself out, nor loses its last life to the draw.
func TestTheBotDoesNotDrawItselfOut(t *testing.T) {
	moves := playerPickMoves(t, 0, 1)
	if i, why := decideOn(t, heuristic.New(), drawPickBoard(direUndercurrentsKey, 19, 1, 30, 20), moves...); i != 1 {
		t.Errorf("one card left: picked %d (%s), want the opponent", i, why)
	}
	if i, why := decideOn(t, heuristic.New(), drawPickBoard(bloodgiftKey, 1, 15, 30, 20), moves...); i != 1 {
		t.Errorf("bot at 1 life: picked %d (%s), want the opponent", i, why)
	}
}

// A draw that also deals damage to the player it picks (Cerebral Vortex)
// keeps the price it had.
func TestADamagingDrawKeepsItsPrice(t *testing.T) {
	v := drawPickBoard(cerebralVortexKey, 19, 15, 30, 20)
	moves := playerPickMoves(t, 0, 1)
	on, _ := decideOn(t, heuristic.New(), v, moves...)
	off, _ := decideOn(t, drawPickHarm(), v, moves...)
	if on != off {
		t.Errorf("Cerebral Vortex's pick moved from %d to %d; the switch reads only a draw that does nothing else to the player", off, on)
	}
}

func TestPricePlayerDrawPicksIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PricePlayerDrawPicks {
		t.Error("DefaultConfig has PricePlayerDrawPicks off")
	}
	if heuristic.BaselineConfig().PricePlayerDrawPicks {
		t.Error("BaselineConfig has PricePlayerDrawPicks on")
	}
}
