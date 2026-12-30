package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// swept_payoff_keep_10323_test.go is #10323 (Config.KeepSweptPayoff):
// data186's seed 18620403 had the bot's own Damnation on the stack, priced
// "its deaths drain 36 for lethal", and the bot fed Syr Konrad to its
// sacrifice outlet before the wipe resolved. A swept payoff still sees the
// sweep's other deaths (CR 603.10a), so sacrificing it first gives them up.

// sweptKonrad is the bot's own Damnation on the stack over Syr Konrad, a
// free outlet, two creatures of the bot's and three of the opponent's,
// with the moves the outlet offers.
func sweptKonrad(t *testing.T, how string) aiseat.Input {
	t.Helper()
	konrad := konradDrain(cardID(1))
	seer := viscera(cardID(2), 0)
	dmn := wipe(cardID(9))
	dmn.Purpose.Sweep.How = how
	item := protocol.StackItemView{ID: "dmn", Kind: "spell", Controller: seatID(0).String(), SourceCardID: cardID(9)}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(11))},
		board(one(konrad), one(seer), bodies(2, 0, 3, 2, 2), bodies(3, 1, 10, 3, 3)),
		withStack(dmn), withStackItems(item), withTurn(5, 0, "precombat_main"))
	return input(0, v, passMove(0),
		sacMove(t, 0, cardID(2), "Sacrifice Syr Konrad", cardID(1)),
		sacMove(t, 0, cardID(2), "Sacrifice Body", cardID(3)),
	)
}

func noSweptPayoff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepSweptPayoff = false
	return heuristic.NewWithConfig(c)
}

// sweptRank is the value Rank gives move index i.
func sweptRank(t *testing.T, p *heuristic.Policy, in aiseat.Input, i int) float64 {
	t.Helper()
	for _, c := range p.Rank(t.Context(), in) {
		if c.Index == i {
			return c.Value
		}
	}
	t.Fatalf("move %d not ranked", i)
	return 0
}

// Under its own Damnation the bot keeps Syr Konrad for the wipe's five
// other deaths and still feeds the outlet a doomed Body; with the switch
// off Konrad is priced as dying anyway, the way seed 18620403 lost it.
func TestSweptPayoffIsNotSacrificedBeforeItsOwnWipe(t *testing.T) {
	in := sweptKonrad(t, "destroy")
	on, body := sweptRank(t, heuristic.New(), in, 1), sweptRank(t, heuristic.New(), in, 2)
	if on >= 0 || on >= body {
		t.Errorf("sacrificing Syr Konrad under its own Damnation priced %.2f (the doomed Body %.2f); want it below a pass and below the Body", on, body)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Sacrifice Syr Konrad" {
		t.Errorf("chose %q; want Konrad kept for the wipe", got)
	}
	off := sweptRank(t, noSweptPayoff(), in, 1)
	if off < 0 {
		t.Errorf("with KeepSweptPayoff off, sacrificing Syr Konrad priced %.2f; want the dying-anyway price (≥ 0) the issue's seed took", off)
	}
}

// An exile sweep kills nothing, so Konrad sees no deaths: no charge.
func TestSweptPayoffUnderAnExileSweepIsNotCharged(t *testing.T) {
	in := sweptKonrad(t, "exile")
	on, off := sweptRank(t, heuristic.New(), in, 1), sweptRank(t, noSweptPayoff(), in, 1)
	if on != off {
		t.Errorf("under an exile sweep, sacrificing Syr Konrad priced %.2f with the switch and %.2f without; want the same", on, off)
	}
}
