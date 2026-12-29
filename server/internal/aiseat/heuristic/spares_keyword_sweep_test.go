package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spares_keyword_sweep_test.go is #8191: a flying-filtered damage sweep
// read by what it says (only_keyword_sweep.go). Heaven's "X damage to
// each creature with flying" now declares OnlyKeyword, and Earthquake's
// "each creature without flying" SparesKeyword, which
// Config.SweepSparesKeyword reads on any sweep.

// heavenAtEndStep is seed 11500300's round-10 window cut down: the end
// step before the bot's turn, Heaven in hand with two Forests, and four
// 1/1 Eldrazi Scions across the table. fliers adds that many 1/1 fliers
// to heuristic1's side.
func heavenAtEndStep(t *testing.T, fliers int) aiseat.Input {
	t.Helper()
	id := cardID(1)
	heaven := spell(id, 0, "Heaven", "{X}{G}")
	heaven.TypeLine = "Instant"
	heaven.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", AmountIsX: true, Partial: true, OnlyKeyword: "flying"}}
	bf := manaLands(2, 0, 100)
	for i := range 4 {
		bf = append(bf, creature(cardID(200+i), 1+i%3, "Eldrazi Scion", 1, 1))
	}
	for i := range fliers {
		bf = append(bf, creature(cardID(300+i), 1, "Bird", 1, 1, keywords("flying")))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(heaven)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(10, 3, "end"))
	m := castMove(t, 0, id, "Cast Heaven for X=1")
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": 1})
	return input(0, v, passMove(0), m)
}

// With no flier on the battlefield Heaven kills nothing, so it is kept.
// With #8100's reader off it reads as Partial alone and is cast at the
// Scions, as in the game.
func TestHeavenWithNoFlierIsKept(t *testing.T) {
	in := heavenAtEndStep(t, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("no flier: chose %q, want a pass", got)
	}
	// #9933: and with LeftoverKeepsWipes off, which keeps the misread
	// wipe off the leftover bar on its own.
	off := withConfig(func(c *heuristic.Config) { c.SweepOnlyKeyword, c.LeftoverKeepsWipes = false, false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Heaven for X=1" {
		t.Errorf("SweepOnlyKeyword off: chose %q, want the cast the game made (the test shows nothing)", got)
	}
	// Guard: three opposing 1/1 fliers in reach of X=1 are what it is for.
	in = heavenAtEndStep(t, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Heaven for X=1" {
		t.Errorf("three fliers: chose %q, want Heaven cast", got)
	}
}

// earthquakePrice is a bare "each creature without flying" sweep's cast
// value in the bot's main phase, X=2, over bf.
func earthquakePrice(t *testing.T, p *heuristic.Policy, bf []protocol.CardView) float64 {
	t.Helper()
	id := cardID(1)
	c := sorcery(id, 0, "Earthquake", "{X}{R}", &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", AmountIsX: true, Partial: true, SparesKeyword: "flying"}})
	v, _ := wipeInput(t, c, bf)
	m := castMove(t, 0, id, "Cast Earthquake")
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": 2})
	return rankValue(t, p, input(0, v, passMove(0), m), "Cast Earthquake")
}

// Earthquake spares an opposing 2/2 flier: on, it is priced as on an
// empty board, and off it was half killed (the Partial share). A 2/2
// without flying is killed whole on, half off.
func TestEarthquakeSparesTheFliers(t *testing.T) {
	flier := []protocol.CardView{creature(cardID(200), 1, "Drake", 2, 2, keywords("flying"))}
	ground := []protocol.CardView{creature(cardID(200), 1, "Bear", 2, 2)}
	on := heuristic.New()
	off := withConfig(func(c *heuristic.Config) { c.SweepSparesKeyword = false })
	empty := earthquakePrice(t, on, nil)
	if f := earthquakePrice(t, on, flier); !nearly(f, empty) {
		t.Errorf("on: the flier priced %.3f, want the empty board's %.3f", f, empty)
	}
	if f, fOff := earthquakePrice(t, on, flier), earthquakePrice(t, off, flier); f >= fOff {
		t.Errorf("the flier: on %.3f, want below off %.3f", f, fOff)
	}
	if g, gOff := earthquakePrice(t, on, ground), earthquakePrice(t, off, ground); g <= gOff {
		t.Errorf("the ground creature: on %.3f, want above off's Partial share %.3f", g, gOff)
	}
}

func TestSweepSparesKeywordIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().SweepSparesKeyword || !heuristic.DefaultConfig().SweepSparesKeyword {
		t.Error("SweepSparesKeyword: want on in DefaultConfig and off in BaselineConfig")
	}
}
