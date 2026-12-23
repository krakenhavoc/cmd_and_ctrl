package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_bullet_text_test.go — #7306: a modal trigger's bullet that declares
// no purpose is read from its printed text (Config.ModeBulletsReadText).
// data33 (#3615) found Black Market Connections taking Sell Contraband
// alone at 33–37 life (seed 733501 A, seat 1, turns 4–7): its bullets
// carry only their labels, so every answer scored nothing and the
// enumerator's first won.

var blackMarketBullets = []bullet{
	{0, protocol.ModeOptionView{Label: "Sell Contraband — Create a Treasure token. You lose 1 life."}},
	{1, protocol.ModeOptionView{Label: "Buy Information — Draw a card. You lose 2 life."}},
	{2, protocol.ModeOptionView{Label: "Hire a Mercenary — Create a 3/2 colorless Shapeshifter creature token with changeling. You lose 3 life."}},
}

// blackMarketInput is seat 0 owing Black Market Connections' "choose one
// or more" in its precombat main, at `life` with `hand` cards, on the
// board `opts` builds.
func blackMarketInput(t *testing.T, life, hand int, opts ...viewOpt) aiseat.Input {
	t.Helper()
	ch := protocol.PendingChoiceView{
		ID: modePickChoice, Kind: "mode_pick", Chooser: seatID(0).String(),
		Reason: "Black Market Connections — choose one or more", ModeMin: 1, ModeMax: 3,
	}
	labels := map[int]string{}
	var idx []int
	for _, b := range blackMarketBullets {
		ch.ModeIndexes = append(ch.ModeIndexes, b.index)
		ch.ModeOptions = append(ch.ModeOptions, b.view.Label)
		ch.ModeBullets = append(ch.ModeBullets, b.view)
		labels[b.index] = b.view.Label
		idx = append(idx, b.index)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHandCount(hand)), newSeat(1), newSeat(2), newSeat(3)},
		append(opts, withTurn(5, 0, "precombat_main"), withChoice(ch))...)
	var moves []legal.Move
	for _, sel := range selections(idx, 1, 3) {
		names := make([]string, 0, len(sel))
		for _, i := range sel {
			names = append(names, strings.SplitN(labels[i], " — ", 2)[0])
		}
		moves = append(moves, choiceMove(t, 0, modePickChoice, strings.Join(names, " + "), map[string]any{"modes": sel}))
	}
	return input(0, v, moves...)
}

func modeBulletsBlind() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ModeBulletsReadText = false
	return heuristic.NewWithConfig(cfg)
}

func TestBlackMarketConnectionsBuysTheCardAtHighLife(t *testing.T) {
	// 733501 A, seat 1, turn 4: 37 life, six cards in hand, no attacker
	// across the table.
	in := blackMarketInput(t, 37, 6)
	got := pickWith(t, heuristic.New(), in)
	if !strings.Contains(got, "Buy Information") {
		t.Errorf("Black Market Connections at 37 life chose %q, want the card (Buy Information) among its bullets", got)
	}
	// #7306's bug, kept runnable: every bullet is worth nothing, so the
	// first answer (Sell Contraband alone) wins.
	if got := pickWith(t, modeBulletsBlind(), in); got != "Sell Contraband" {
		t.Errorf("ModeBulletsReadText off chose %q, want the first answer (Sell Contraband)", got)
	}
}

func TestBlackMarketConnectionsPaysTheLeastLifeFacingLethal(t *testing.T) {
	// 5 life, and an opponent's 6/6 across the table: every point is
	// dear, and one bullet must be chosen.
	board := withBattlefield(creature(cardID(1), 1, "Craterhoof Behemoth", 6, 6))
	in := blackMarketInput(t, 5, 4, board)
	if got := pickWith(t, heuristic.New(), in); got != "Sell Contraband" {
		t.Errorf("Black Market Connections at 5 life facing a 6/6 chose %q, want Sell Contraband alone", got)
	}
}

func TestBulletTextLeavesAnUnreadSentenceAlone(t *testing.T) {
	// "Exile the top two cards" is not read: the bullet stays at nothing,
	// so the readable Treasure bullet is chosen over it on an "up to one".
	in := modePickInput(t, 0, 1, []bullet{
		{0, protocol.ModeOptionView{Label: "Exile the top two cards of your library. Until the end of your next turn, you may play those cards."}},
		{1, protocol.ModeOptionView{Label: "Create three Treasure tokens."}},
	})
	if got := pickWith(t, heuristic.New(), in); got != "Create three Treasure tokens." {
		t.Errorf("chose %q, want the three Treasures", got)
	}
	if got := pickWith(t, modeBulletsBlind(), in); got != "none" {
		t.Errorf("ModeBulletsReadText off chose %q, want none", got)
	}
}
