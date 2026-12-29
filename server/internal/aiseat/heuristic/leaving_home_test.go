package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leaving_home_test.go covers Config.HomeSkipsLeaving (#9988): a creature
// a waiting delayed trigger removes this turn is not a blocker at home.

// gatekeeperBoard is look24's seed 2424000, round 8, cut down: the bot on
// 3 life in its declare attackers step with an unearthed Molten Gatekeeper
// (2/3, haste) and a 6/5. The opponent's three attackers are tapped and
// one 1/1 is home. With exiled, unearth's delayed trigger exiles the
// Gatekeeper at the end step.
func gatekeeperBoard(t *testing.T, exiled bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	gate, big := cardID(1), cardID(2)
	opts := []viewOpt{
		withTurn(30, 0, "declare_attackers"),
		withBattlefield(
			creature(gate, 0, "Molten Gatekeeper", 2, 3, keywords("haste")),
			creature(big, 0, "Purphoros, God of the Forge", 6, 5, keywords("indestructible")),
			creature(cardID(10), 1, "Phyrexian Wurm", 3, 3, tapped()),
			creature(cardID(11), 1, "Phyrexian Wurm", 3, 3, tapped()),
			creature(cardID(12), 1, "Craterhoof Behemoth", 5, 5, tapped()),
			creature(cardID(13), 1, "Bird", 1, 1, sick()),
		),
	}
	if exiled {
		opts = append(opts, withDelayed(protocol.DelayedTriggerView{
			ID: "unearth", Controller: seatID(0).String(), Source: gate, At: "end", Cards: []string{gate},
			Label:   "Unearth — exile the returned creature",
			Removes: &protocol.DelayedRemovalView{How: "exile", Cards: []string{gate}},
		}))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(3)), newSeat(1, withLife(17))}, opts...)
	return v, []legal.Move{passMove(0), attackMove(t, 0, gate, 1), attackMove(t, 0, big, 1)}
}

func withoutHomeSkipsLeaving() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HomeSkipsLeaving = false })
}

// Seed 2424000, round 8: the unearthed Gatekeeper stayed home at 3 life.
func TestAnUnearthedCreatureAttacksAtLowLife(t *testing.T) {
	v, moves := gatekeeperBoard(t, true)
	in := input(0, v, moves...)
	gate := moves[1].Label
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != gate {
		t.Errorf("chose %q, want %q: the end step exiles it, so it blocks nothing", got, gate)
	}
	if got := chose(t, in, decide(t, withoutHomeSkipsLeaving(), in)); got == gate {
		t.Errorf("switch off chose %q; the test no longer shows the difference", got)
	}
}

// With no delayed trigger the Gatekeeper is a blocker like any other, and
// the switch changes nothing.
func TestACreatureThatStaysIsStillHome(t *testing.T) {
	v, moves := gatekeeperBoard(t, false)
	in := input(0, v, moves...)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withoutHomeSkipsLeaving(), in))
	if on != off {
		t.Errorf("chose %q, and %q with the switch off; want the same with nothing leaving", on, off)
	}
}
