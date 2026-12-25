package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// only_keyword_sweep_test.go is Config.SweepOnlyKeyword
// (only_keyword_sweep.go, #8100).

// flierSweep is the bot's Giant beside Viscera Seer and Blood Artist
// under an opponent's Whiptongue-shaped "destroy all creatures with
// flying", the Giant with flying or without.
func flierSweep(t *testing.T, flying bool) aiseat.Input {
	t.Helper()
	seer := viscera(cardID(1), 0)
	artist := payoff(cardID(2), 0, "Blood Artist")
	giant := creature(cardID(3), 0, "Giant", 6, 6)
	giant.ManaCost = "{4}{B}{B}"
	if flying {
		giant.Abilities = append(giant.Abilities, "flying")
	}
	sweep, item := removal(1, cardID(9), "")
	sweep.Name = "Whirlwind"
	sweep.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy", Partial: true, OnlyKeyword: "flying"}}
	item.Targets = nil
	v := respond([]protocol.CardView{seer, artist, giant}, sweep, item)
	return input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Giant", cardID(3)))
}

// A Giant without flying is not in the sweep: it is kept. One with
// flying is in it whole, so it goes to the Seer for the Blood Artist
// trigger. (The judged window, a Ballista firing its counters with no
// flying, is suite/issue8100_test.go.)
func TestOnlyKeywordSweepSparesTheRest(t *testing.T) {
	in := flierSweep(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("Giant without flying: chose %q, want a pass", got)
	}
	in = flierSweep(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Sacrifice Giant" {
		t.Errorf("Giant with flying: chose %q, want the doomed Giant sacrificed", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.SweepOnlyKeyword = false })
	// Off, the Partial share leaves the flier half kept, so it is not
	// sacrificed: the switch is what reads the whole set.
	in = flierSweep(t, true)
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Errorf("off, Giant with flying: chose %q, want a pass (the test shows nothing)", got)
	}
}

func TestSweepOnlyKeywordIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().SweepOnlyKeyword || !heuristic.DefaultConfig().SweepOnlyKeyword {
		t.Error("SweepOnlyKeyword: want on in DefaultConfig and off in BaselineConfig")
	}
}
