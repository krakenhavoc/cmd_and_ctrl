package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_hold_test.go is #9818's Config.SweepWaitsForMyUntap, cut down
// from look18's seed 1018106 turn 5: esper-control overloads Cyclonic
// Rift in its own first main phase, tapping out, at a board of cheap
// permanents.

const riftOverloadLabel = "Cast Cyclonic Rift (overload)"

func noSweepHold() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SweepWaitsForMyUntap = false
	return heuristic.NewWithConfig(c)
}

// riftHoldTable is a four-seat table on turn 5 whose active seat and step
// are given, with the bot (seat 0) holding Cyclonic Rift on seven
// untapped Islands, each opponent with three 4/4s and five cards in hand,
// and the bot's own creatures in mine.
func riftHoldTable(t *testing.T, active int, step string, oppLife int, mine []protocol.CardView, opts ...cardOpt) aiseat.Input {
	t.Helper()
	id := cardID(20)
	rift := protocol.CardView{
		InstanceID: id, Name: "Cyclonic Rift", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Instant", ManaCost: "{1}{U}", KnownByYou: true,
		AlternativeCosts: []protocol.AlternativeCostView{{
			Key: "overload", ManaCost: "{6}{U}",
			Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "nonland_permanents", How: "bounce", OpponentsOnly: true}},
		}},
	}
	opp := append(bigArmy(1, 3, 200), append(bigArmy(2, 3, 210), bigArmy(3, 3, 220)...)...)
	for i := range opp {
		for _, o := range opts {
			o(&opp[i])
		}
	}
	bf := append(manaLands(7, 0, 100), append(opp, mine...)...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(rift)), newSeat(1, withHandCount(5), withLife(oppLife)),
		newSeat(2, withHandCount(5), withLife(oppLife)), newSeat(3, withHandCount(5), withLife(oppLife)),
	}, withBattlefield(bf...), withTurn(5, active, step))
	v.Turn.PriorityHolder = 0
	ns := (active + 1) % 4
	v.Turn.NextSeat = &ns
	over := castMove(t, 0, id, riftOverloadLabel)
	over.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "alternative_cost": "overload"})
	return input(0, v, passMove(0), over)
}

// The issue's window: the bot's own first main phase, no attack to open.
func TestAnInstantSweepWaitsForTheEndStepBeforeMyTurn(t *testing.T) {
	in := riftHoldTable(t, 0, "precombat_main", 40, nil)
	if got := chose(t, in, decide(t, noSweepHold(), in)); got != riftOverloadLabel {
		t.Fatalf("with SweepWaitsForMyUntap off chose %q, want the overload: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the Rift held", got, d.Reason)
	}
	if heuristic.BaselineConfig().SweepWaitsForMyUntap {
		t.Fatal("baseline must cast an instant sweep as before")
	}
}

// Where the hold waits for, and the windows that let it go.
func TestAHeldInstantSweepIsCastWhenItsWindowComes(t *testing.T) {
	attackers := func(c *protocol.CardView) { c.AttackingTarget = seatID(0).String() }
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"the end step before the bot's turn", riftHoldTable(t, 3, "end", 40, nil)},
		{"an opponent attacks the bot", riftHoldTable(t, 1, "declare_attackers", 40, nil, attackers)},
		{"it opens a lethal swing", riftHoldTable(t, 0, "precombat_main", 10, bigArmy(0, 3, 300))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := decide(t, heuristic.New(), tc.in)
			if got := chose(t, tc.in, d); got != riftOverloadLabel {
				t.Errorf("chose %q (%q), want the overload", got, d.Reason)
			}
		})
	}
}

// An opponent's item on the stack that targets nothing the sweep takes is
// no reason to fire (seed 28510106 turn 7 on the branch: group-hug's Horn
// of Greed draw trigger released the overload in the bot's own main).
func TestAnInstantSweepStaysHeldOverAnOpponentsUntargetedTrigger(t *testing.T) {
	in := riftHoldTable(t, 0, "precombat_main", 40, nil)
	in.View.StackItems = []protocol.StackItemView{{
		ID: "horn", Kind: "triggered", Controller: seatID(1).String(), Label: "Horn of Greed — that player draws a card",
	}}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the Rift held", got, d.Reason)
	}
	in.View.StackItems[0].Targets = []protocol.TargetRefView{{Kind: "card", ID: cardID(200)}}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != riftOverloadLabel {
		t.Errorf("with the trigger aimed at a 4/4 it takes, chose %q (%q), want the overload", got, d.Reason)
	}
}
