package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plain_bullet_test.go — #7306 (data33, seed 733501 A, seat 1): Black
// Market Connections' bullets declare no purpose, so every answer to its
// "choose one or more" scored 0 or less and the bot took the enumerator's
// first, Sell Contraband alone, at 37 life as at 5. With
// Config.PricePlainBullets a bullet with no declared purpose and no target
// clause whose sentences are all plain ones (a Treasure, a draw, a
// creature token of a printed size, "you gain/lose N life") is priced as
// the same declared purpose would be, its life loss charged at the life
// the opposing board leaves.

func blackMarketBullets() []bullet {
	return []bullet{
		{0, untargeted("Sell Contraband — Create a Treasure token. You lose 1 life.", nil)},
		{1, untargeted("Buy Information — Draw a card. You lose 2 life.", nil)},
		{2, untargeted("Hire a Mercenary — Create a 3/2 colorless Shapeshifter creature token with changeling. You lose 3 life.", nil)},
	}
}

// blackMarketInput is seat 0 owing Black Market Connections' "choose one
// or more" at `life`, with `hand` cards, on the board `opts` builds.
func blackMarketInput(t *testing.T, life, hand int, opts ...viewOpt) aiseat.Input {
	t.Helper()
	ch := protocol.PendingChoiceView{
		ID: modePickChoice, Kind: "mode_pick", Chooser: seatID(0).String(),
		Reason: "Choose one or more", ModeMin: 1, ModeMax: 3,
	}
	labels := map[int]string{}
	var idx []int
	for _, b := range blackMarketBullets() {
		ch.ModeIndexes = append(ch.ModeIndexes, b.index)
		ch.ModeOptions = append(ch.ModeOptions, b.view.Label)
		ch.ModeBullets = append(ch.ModeBullets, b.view)
		labels[b.index] = strings.SplitN(b.view.Label, " — ", 2)[0]
		idx = append(idx, b.index)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHandCount(hand)), newSeat(1), newSeat(2), newSeat(3)},
		append(opts, withChoice(ch))...)
	var moves []legal.Move
	for _, sel := range selections(idx, 1, 3) {
		names := make([]string, 0, len(sel))
		for _, i := range sel {
			names = append(names, labels[i])
		}
		moves = append(moves, choiceMove(t, 0, modePickChoice, strings.Join(names, " + "), map[string]any{"modes": sel}))
	}
	return input(0, v, moves...)
}

func noPlainBullets() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PricePlainBullets = false
	return heuristic.NewWithConfig(cfg)
}

// At 37 life with a quiet table the card is worth 2 life and the 3/2 is
// worth 3: the issue's turns 4 to 7.
func TestBlackMarketConnectionsTakesTheCardAtHighLife(t *testing.T) {
	in := blackMarketInput(t, 37, 6)
	got := pickWith(t, heuristic.New(), in)
	if !strings.Contains(got, "Buy Information") || !strings.Contains(got, "Hire a Mercenary") {
		t.Errorf("at 37 life chose %q, want the card and the 3/2", got)
	}
	if got := pickWith(t, noPlainBullets(), in); got != "Sell Contraband" {
		t.Errorf("switch off: chose %q, want the first answer, Sell Contraband alone", got)
	}
}

// At 5 life facing an attack every point is dear: one bullet is required,
// and the cheapest is the Treasure.
func TestBlackMarketConnectionsTakesOnlyTheTreasureAtLowLife(t *testing.T) {
	attackers := withBattlefield(
		creature(cardID(20), 1, "Craterhoof Behemoth", 5, 5),
		creature(cardID(21), 2, "Grizzly Bears", 2, 2),
	)
	in := blackMarketInput(t, 5, 4, attackers)
	if got := pickWith(t, heuristic.New(), in); got != "Sell Contraband" {
		t.Errorf("at 5 life facing an attack chose %q, want Sell Contraband alone", got)
	}
}

// A bullet with a sentence the policy cannot read stays at nothing, and so
// does a bullet whose life loss would kill the bot.
func TestPlainBulletReadsOnlyPlainSentences(t *testing.T) {
	for _, tc := range []struct {
		label string
		plain bool
	}{
		{"Create a Treasure token.", true},
		{"Draw two cards.", true},
		{"Create a 1/1 white Bird creature token with flying.", true},
		{"Create two 1/1 red Goblin creature tokens.", true},
		{"You gain 3 life.", true},
		{"Scry 2.", false},
		{"Create a Treasure token. Scry 1.", false},
		{"Each player sacrifices a creature of their choice.", false},
		{"Create a token that's a copy of target creature.", false},
		{"Create a 1/1 creature token with \"This creature can't block.\"", false},
	} {
		_, ok := heuristic.PlainBulletPurposeForTest(tc.label)
		if ok != tc.plain {
			t.Errorf("%q: plain %v, want %v", tc.label, ok, tc.plain)
		}
	}
}
