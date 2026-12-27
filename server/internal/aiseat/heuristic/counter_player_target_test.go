package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_player_target_test.go is #8571's Config.CounterPlayerTargetByHarm:
// a spell that names the bot and declares only its caster's draw is
// priced by its mana value, not at CounterValue.

// probeTable is seat 1 casting sorcery `name` at the bot (seat 0), the
// bot holding Negate and Counterspell with mana open (two counters, as
// esper-control held in judged98's game) and every opponent holding
// cards.
func probeTable(t *testing.T, name, cost string, purpose *protocol.PurposeView) aiseat.Input {
	t.Helper()
	s := spell(cardID(30), 1, name, cost)
	s.TypeLine = "Sorcery"
	s.Purpose = purpose
	negate := spell(cardID(1), 0, "Negate", "{1}{U}")
	counter := spell(cardID(2), 0, "Counterspell", "{U}{U}")
	item := protocol.StackItemView{ID: "item-probe", Kind: "spell", Controller: s.Controller, SourceCardID: s.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(0).String()}}}
	board := append(manaLands(4, 0, 100), manaLands(4, 1, 200)...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(negate, counter)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(board...),
		withStack(s), withStackItems(item),
		withTurn(11, 1, "postcombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, negate.InstanceID, "Negate it", cardTarget(s.InstanceID)),
		castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(s.InstanceID)))
}

// probePurpose is Gitaxian Probe's catalog declaration (as Peek's).
func probePurpose() *protocol.PurposeView {
	return &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}
}

// Seed 9800105, game fd7d0ae5, turn 11 (#8571): no counter goes at a
// Gitaxian Probe naming the bot; with the switch off one does, as Negate
// did in the game.
func TestCounterKeptOffAProbeNamingTheBot(t *testing.T) {
	in := probeTable(t, "Gitaxian Probe", "{U/P}", probePurpose())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q at a Gitaxian Probe, want to keep its counters", got)
	}
	off := heuristic.DefaultConfig()
	off.CounterPlayerTargetByHarm = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Pass priority" {
		t.Errorf("with CounterPlayerTargetByHarm off the heuristic passed; the test no longer shows the difference")
	}
}

// Controls: a spell at the bot that declares nothing (an undeclared Mind
// Rake) or declares harm (a discard at its target player) is priced as
// aimed at the bot whether the switch is on or off.
func TestCounterAtAnUndeclaredOrHarmfulSpellIgnoresTheSwitch(t *testing.T) {
	for _, tc := range []struct {
		name    string
		purpose *protocol.PurposeView
	}{
		{"Mind Rake", nil},
		{"Mind Rot", &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Discards: 2}}}},
	} {
		in := probeTable(t, tc.name, "{2}{B}", tc.purpose)
		on := chose(t, in, decide(t, heuristic.New(), in))
		off := heuristic.DefaultConfig()
		off.CounterPlayerTargetByHarm = false
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != on {
			t.Errorf("%s: %q with the switch on, %q off; the switch must not touch it", tc.name, on, got)
		}
		if on == "Pass priority" {
			t.Errorf("%s: the heuristic passed; the control no longer shows a counter at a spell aimed at the bot", tc.name)
		}
	}
}
