package heuristic_test

import (
	"context"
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

// #6639's second half: Strike It Rich's board with the card given
// jump-start instead. The graveyard cast discards a card, so the cast
// from hand keeps the spell, not the card: a smaller credit than
// flashback's, still applied.
func TestJumpStartCardFromHandKeepsLessThanFlashback(t *testing.T) {
	flash := strikeItRichBoard(t, "{2}{R}")
	jump := strikeItRichBoard(t, "")
	jump.View.Seats[0].Hand.Cards[0].JumpStartCost = "{R}"
	none := strikeItRichBoard(t, "")
	score := func(in aiseat.Input, mut func(*heuristic.Config)) float64 {
		t.Helper()
		cfg := heuristic.DefaultConfig()
		if mut != nil {
			mut(&cfg)
		}
		for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
			if moveLabel(in, aiseat.Decision{Index: c.Index}) == "Cast Strike It Rich" {
				return c.Value
			}
		}
		t.Fatal("no score for the cast")
		return 0
	}
	f, j, n := score(flash, nil), score(jump, nil), score(none, nil)
	if !(n < j && j < f) {
		t.Fatalf("cast priced none %.2f, jump-start %.2f, flashback %.2f; want none < jump-start < flashback", n, j, f)
	}
	if off := score(jump, func(c *heuristic.Config) { c.PriceHandRecastDiscard = false }); off != n {
		t.Fatalf("with PriceHandRecastDiscard off the jump-start cast is %.2f; want the whole card charged (%.2f)", off, n)
	}
}
