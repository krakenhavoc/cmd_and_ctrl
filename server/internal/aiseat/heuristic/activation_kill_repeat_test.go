package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_kill_repeat_test.go is Config.RepeatedActivationKills
// (#6610): the same mana-cost drain, paid twice from the open mana,
// takes the last life where one activation is short.

// ishkanahTwice is ishkanahKill's board with lands Swamps and spiders
// Spider tokens, and seat 1 on life. pending copies of the drain at seat
// 1 are already on the stack.
func ishkanahTwice(t *testing.T, lands, spiders, life, pending int) aiseat.Input {
	t.Helper()
	ish := creature(cardID(1), 0, "Ishkanah, Grafwidow", 3, 5)
	ish.TypeLine = "Legendary Creature — Spider"
	ish.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: spiderDrain, ManaCost: "{6}{B}", TargetMode: "player",
		Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, LifeLossPerControlled: "spider"}),
	}}
	board := append([]protocol.CardView{ish}, swamps(lands, 100)...)
	for i := range 5 {
		board = append(board, creature(cardID(70+i), 1, "Wall", 0, 4))
	}
	for i := range spiders {
		s := creature(cardID(50+i), 0, "Spider", 1, 2)
		s.TypeLine = "Token Creature — Spider"
		board = append(board, s)
	}
	bw := creature(cardID(2), 0, "Beast Whisperer", 4, 5)
	bw.ManaCost = "{4}{G}{G}"
	bw.TypeLine = "Creature — Elf Druid"
	opts := []viewOpt{withBattlefield(board...), withTurn(44, 0, "precombat_main")}
	var items []protocol.StackItemView
	for range pending {
		items = append(items, protocol.StackItemView{
			ID: cardID(90 + len(items)), Kind: "activated", Controller: seatID(0).String(),
			SourceCardID: ish.InstanceID, Label: spiderDrain,
			Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(1).String()}},
		})
	}
	if len(items) > 0 {
		opts = append(opts, withStackItems(items...))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bw)), newSeat(1), newSeat(2)}, opts...)
	v.Seats[1].Life = life
	v.Seats[2].Life = 30
	cost := &legal.MoveCost{Mana: "{6}{B}"}
	return input(0, v, passMove(0),
		castMove(t, 0, bw.InstanceID, "Cast Beast Whisperer"),
		activateMove(t, 0, ish.InstanceID, spiderDrain, cost, playerTarget(2)),
		activateMove(t, 0, ish.InstanceID, spiderDrain, cost, playerTarget(1)))
}

func TestIshkanahsDrainTwiceTakesTheLastLife(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.RepeatedActivationKills = false })
	// Fourteen Swamps pay {6}{B} twice; Ishkanah and one Spider make each
	// drain 2. Seat 1 on 4 dies to two.
	in := ishkanahTwice(t, 14, 1, 4, 0)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != spiderDrain || !strings.Contains(d.Reason, "activation kill") ||
		!strings.Contains(string(in.Moves[d.Index].Params), seatID(1).String()) {
		t.Fatalf("seat 1 on 4 under two 2-point drains: chose %q (%s); want the drain at seat 1", got, d.Reason)
	}
	if d := decide(t, off, in); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("with the switch off: %q; one drain is short", d.Reason)
	}
	// One life more than two drains make: no kill.
	if d := decide(t, heuristic.New(), ishkanahTwice(t, 14, 1, 5, 0)); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("seat 1 on 5 under two 2-point drains: %q", d.Reason)
	}
	// Thirteen Swamps pay it once: no kill.
	if d := decide(t, heuristic.New(), ishkanahTwice(t, 13, 1, 4, 0)); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("thirteen Swamps pay one drain only: %q", d.Reason)
	}
	// The second activation: one copy is on the stack and seven Swamps
	// pay the other.
	in = ishkanahTwice(t, 7, 1, 4, 1)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != spiderDrain || !strings.Contains(d.Reason, "activation kill") {
		t.Errorf("one drain on the stack and one paid: chose %q (%s); want the second drain", chose(t, in, d), d.Reason)
	}
}

func TestBaselineLeavesRepeatedActivationKillsOff(t *testing.T) {
	if heuristic.BaselineConfig().RepeatedActivationKills || !heuristic.DefaultConfig().RepeatedActivationKills {
		t.Error("RepeatedActivationKills: want on by default and off in the baseline")
	}
}
