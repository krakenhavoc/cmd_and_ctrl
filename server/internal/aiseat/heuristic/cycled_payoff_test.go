package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cycled_payoff_test.go is Config.PriceCycledPayoffs (#8705): a cycling
// row prices its card's own "when you cycle this card" trigger.

func noCycledPayoffs() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCycledPayoffs = false
	return heuristic.NewWithConfig(c)
}

// sharkTyphoon is the card in hand with its cycling row as the catalog
// declares it.
func sharkTyphoon() protocol.CardView {
	c := spell(cardID(20), 0, "Shark Typhoon", "{5}{U}")
	c.TypeLine = "Enchantment"
	return withHandRow(c, "{X}{1}{U}", &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1,
		CycledPayoff: true, CreatureTokenSizeX: true, CreatureTokenKeywords: "flying"})
}

// sharkCycle is the end step before the bot's turn with Shark Typhoon in
// hand, seven lands up and the cycle at X.
func sharkCycle(t *testing.T, x int) aiseat.Input {
	t.Helper()
	c := sharkTyphoon()
	return handTable(c, nil, withParam(t, rowMove(t, c.InstanceID, "Cycle"), "x_value", x), withTurn(9, 3, "end"))
}

func TestSharkTyphoonCyclesForItsShark(t *testing.T) {
	on4, off4 := valueOfMove(t, heuristic.New(), sharkCycle(t, 4), 1), valueOfMove(t, noCycledPayoffs(), sharkCycle(t, 4), 1)
	on0, off0 := valueOfMove(t, heuristic.New(), sharkCycle(t, 0), 1), valueOfMove(t, noCycledPayoffs(), sharkCycle(t, 0), 1)
	t.Logf("X=4: on %.2f, off %.2f; X=0: on %.2f, off %.2f", on4, off4, on0, off0)
	if in := sharkCycle(t, 4); chose(t, in, decide(t, heuristic.New(), in)) != "Cycle" {
		t.Errorf("X=4 at the end step before its turn: chose to pass, want the cycle for a 4/4 flier")
	}
	if on4 < off4+1 {
		t.Errorf("X=4: the cycle is %.2f, %.2f without the Shark: want the 4/4 flier counted", on4, off4)
	}
	if on0 != off0 {
		t.Errorf("X=0: the cycle is %.2f, %.2f off: a 0/0 Shark is nothing", on0, off0)
	}
}

// decreeOfPain is the card in hand with its cycling row as the catalog
// declares it.
func decreeOfPain() protocol.CardView {
	c := spell(cardID(20), 0, "Decree of Pain", "{6}{B}{B}")
	c.TypeLine = "Sorcery"
	return withHandRow(c, "{3}{B}{B}", &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1, CycledPayoff: true,
		Sweep: &protocol.SweepView{Matches: "creatures", How: "minus", Amount: 2}})
}

// decreeCycle is the bot's main phase with Decree of Pain in hand, seven
// lands up, and theirs and mine on the battlefield.
func decreeCycle(t *testing.T, mine, theirs int) aiseat.Input {
	t.Helper()
	c := decreeOfPain()
	var bf []protocol.CardView
	for i := range mine {
		bf = append(bf, creature(cardID(60+i), 0, "Grizzly Bears", 2, 2))
	}
	for i := range theirs {
		bf = append(bf, creature(cardID(70+i), 1+i%3, "Grizzly Bears", 2, 2))
	}
	return handTable(c, bf, rowMove(t, c.InstanceID, "Cycle"), onStep("precombat_main"))
}

func TestDecreeOfPainCyclesAsASweep(t *testing.T) {
	oneSided, oneSidedOff := valueOfMove(t, heuristic.New(), decreeCycle(t, 0, 6), 1), valueOfMove(t, noCycledPayoffs(), decreeCycle(t, 0, 6), 1)
	even, evenOff := valueOfMove(t, heuristic.New(), decreeCycle(t, 3, 3), 1), valueOfMove(t, noCycledPayoffs(), decreeCycle(t, 3, 3), 1)
	t.Logf("one-sided: on %.2f, off %.2f; even: on %.2f, off %.2f", oneSided, oneSidedOff, even, evenOff)
	if oneSided <= oneSidedOff {
		t.Errorf("six of their 2/2s die to the cycle: %.2f, %.2f without the sweep", oneSided, oneSidedOff)
	}
	if even >= oneSided {
		t.Errorf("an even board's cycle is %.2f, a one-sided one's %.2f: want the one-sided sweep preferred", even, oneSided)
	}
	if in := decreeCycle(t, 0, 6); chose(t, in, decide(t, heuristic.New(), in)) != "Cycle" {
		t.Error("one-sided board: chose to pass, want the cycle")
	}
}

func TestPriceCycledPayoffsDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().PriceCycledPayoffs {
		t.Error("DefaultConfig has PriceCycledPayoffs off")
	}
	if heuristic.BaselineConfig().PriceCycledPayoffs {
		t.Error("BaselineConfig has PriceCycledPayoffs on")
	}
}
