package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// strikeItRichBoard is judged-7f1eb202-49-s2's turn 1 (#6639): a Mountain
// open, Strike It Rich ({R}: a Treasure; flashback {2}{R}) in hand and
// nothing else castable. flashback is the wire's flashback_cost.
func strikeItRichBoard(t *testing.T, flashback string) aiseat.Input {
	t.Helper()
	strike := spell(cardID(10), 0, "Strike It Rich", "{R}")
	strike.TypeLine = "Sorcery"
	strike.Purpose = &protocol.PurposeView{Tokens: 1}
	strike.FlashbackCost = flashback
	guttersnipe := creature(cardID(11), 0, "Guttersnipe", 2, 2, withCost("{2}{R}"))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(strike, guttersnipe)), newSeat(1)},
		withTurn(1, 0, "precombat_main"),
		withBattlefield(land(cardID(1), 0)),
	)
	return input(0, v, passMove(0), stampedCast(t, cardID(10), "Cast Strike It Rich", "{R}"))
}

func TestFlashbackCardFromHandKeepsItsGraveyardCast(t *testing.T) {
	in := strikeItRichBoard(t, "{2}{R}")
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Strike It Rich" {
		t.Fatalf("the bot makes %q (%s); want Strike It Rich: the card stays a cast in the graveyard", moveLabel(in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.PriceHandFlashback = false })
	if moveLabel(in, off) != "Pass priority" {
		t.Fatalf("with PriceHandFlashback off the bot makes %q (%s); this board no longer shows the problem", moveLabel(in, off), off.Reason)
	}
}

// Without flashback on the wire the card is charged whole, as before.
func TestCardWithoutFlashbackIsChargedWhole(t *testing.T) {
	in := strikeItRichBoard(t, "")
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Pass priority" {
		t.Fatalf("the bot makes %q (%s); a one-Treasure sorcery with no flashback was below passing", moveLabel(in, d), d.Reason)
	}
}
