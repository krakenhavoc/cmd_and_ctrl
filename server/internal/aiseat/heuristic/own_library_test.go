package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_library_test.go — ADR 0247 §2 (#8362): with
// Config.DrawsReadOwnLibrary, a reveal for lands is priced off the bot's
// own decklist, so a deck with few lands left expects fewer.

// deckMulchRank prices a Mulch-like reveal (four cards, lands to hand)
// for seat 0 told `deck`, on four Forests with the land drop used and a
// library of 80.
func deckMulchRank(t *testing.T, on bool, deck []aiseat.DeckCard, tellSeat int) float64 {
	t.Helper()
	ps := protocol.PurposeView{RevealsLandsToHand: 4}
	mulch := spell(cardID(20), 0, "Reveal Lands", "{1}{G}")
	mulch.TypeLine, mulch.Purpose = "Sorcery", &ps
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, planForest(cardID(i+1)))
	}
	seat := func(p *protocol.PlayerView) {
		p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, 1
		p.Library.Count = 80
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(mulch), seat), newSeat(1)},
		withTurn(4, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0), stampedCast(t, cardID(20), "Cast Reveal Lands", "{1}{G}"))
	cfg := heuristic.DefaultConfig()
	cfg.PriceRevealedLands = true
	cfg.DrawsReadOwnLibrary = on
	pol := heuristic.NewWithConfig(cfg)
	pol.SetOwnDeck(seatID(tellSeat), deck)
	return rankValue(t, pol, in, "Cast Reveal Lands")
}

func deckOf(lands int) []aiseat.DeckCard {
	return []aiseat.DeckCard{
		{Name: "Forest", Land: true, Count: lands},
		{Name: "Reveal Lands", ManaValue: 2, Count: 1},
		{Name: "Bear", ManaValue: 2, Count: 84 - lands},
	}
}

func TestARevealForLandsReadsTheOwnDeck(t *testing.T) {
	rich, poor := deckMulchRank(t, true, deckOf(60), 0), deckMulchRank(t, true, deckOf(10), 0)
	if rich <= poor {
		t.Errorf("a library of 56 lands prices the reveal at %+.2f, want more than %+.2f for 6", rich, poor)
	}
	if off := deckMulchRank(t, false, deckOf(10), 0); off == poor {
		t.Errorf("switch off prices it %+.2f, the same as the deck of 6 lands left: the deck was not read", off)
	}
	// Told a deck for another seat, the policy does not use it.
	if other, off := deckMulchRank(t, true, deckOf(10), 1), deckMulchRank(t, false, deckOf(10), 1); other != off {
		t.Errorf("a deck told for seat 1 moved seat 0's price: %+.2f, want %+.2f", other, off)
	}
}
