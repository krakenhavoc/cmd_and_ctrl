package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fabricate_payoff_test.go is #10185's Config.FabricateFeedsPayoff: seed
// 170401 T7, Angelic Aberration entered under Cayth, Famed Mechanist, and
// the granted fabricate 1 resolved first. The bot took the +1/+1 counter,
// so the Aberration's sacrifice, still on the stack, found no Servo to
// trade for a 4/4 flying Angel.

const aberrationLabel = "Angelic Aberration — sacrifice any number of creatures each with base power or toughness 1 or less, then create that many 4/4 Eldrazi Angels"

// fabricateOnAberration answers fabricate n on the Aberration, with its
// own sacrifice trigger on the stack when pending is true.
func fabricateOnAberration(t *testing.T, p *heuristic.Policy, n int, pending bool) string {
	t.Helper()
	src := aberrationSource()
	opts := []viewOpt{
		withBattlefield(src, creature(cardID(5), 0, "Cayth, Famed Mechanist", 2, 4), creature(cardID(4), 1, "Grizzly Bears", 2, 2)),
		withTurn(7, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "fab", Kind: "confirm", Chooser: seatID(0).String(), Source: src.InstanceID,
			Reason:         "Angelic Aberration — fabricate 1",
			AcceptCounters: n, DeclineTokens: n,
		}),
	}
	if pending {
		opts = append(opts, withStackItems(protocol.StackItemView{
			ID: "aberration-trigger", Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
			SourceCardID: src.InstanceID, Label: aberrationLabel,
		}))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, opts...)
	in := input(0, v,
		choiceMove(t, 0, "fab", "counters", map[string]any{"apply": true}),
		choiceMove(t, 0, "fab", "servos", map[string]any{"apply": false}),
	)
	return chose(t, in, decide(t, p, in))
}

func noFabricateFeedsPayoff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FabricateFeedsPayoff = false
	return heuristic.NewWithConfig(c)
}

func TestFabricateMakesTheServoTheAberrationWaitsFor(t *testing.T) {
	for _, n := range []int{1, 2} {
		if got := fabricateOnAberration(t, heuristic.New(), n, true); got != "servos" {
			t.Errorf("fabricate %d with the Aberration's sacrifice pending: chose %q, want the Servos it trades for Angels", n, got)
		}
		if got := fabricateOnAberration(t, noFabricateFeedsPayoff(), n, true); got != "counters" {
			t.Errorf("fabricate %d with FabricateFeedsPayoff off: chose %q; the test no longer shows the difference", n, got)
		}
	}
}

// With nothing pending that eats the Servos, the choice is as before.
func TestFabricateWithoutAPendingPayoffIsUnchanged(t *testing.T) {
	if got := fabricateOnAberration(t, heuristic.New(), 1, false); got != "counters" {
		t.Errorf("fabricate with nothing pending: chose %q, want the counters as before", got)
	}
}

// An opponent's pending sacrifice payoff doesn't buy the bot anything.
func TestFabricateIgnoresAnOpponentsPendingPayoff(t *testing.T) {
	src := aberrationSource()
	theirs := creature(cardID(6), 1, "Angelic Aberration", 4, 4, withSacrificePayoff(aberrationLabel, aberrationPayoff))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, theirs),
		withTurn(7, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "fab", Kind: "confirm", Chooser: seatID(0).String(), Source: src.InstanceID,
			Reason: "Angelic Aberration — fabricate 1", AcceptCounters: 1, DeclineTokens: 1,
		}),
		withStackItems(protocol.StackItemView{
			ID: "their-trigger", Kind: "triggered", Controller: seatID(1).String(), Owner: seatID(1).String(),
			SourceCardID: theirs.InstanceID, Label: aberrationLabel,
		}))
	in := input(0, v,
		choiceMove(t, 0, "fab", "counters", map[string]any{"apply": true}),
		choiceMove(t, 0, "fab", "servos", map[string]any{"apply": false}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "counters" {
		t.Errorf("chose %q with only an opponent's payoff pending, want the counters", got)
	}
}
