package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_kill_test.go is Config.ActivationKills (#6610): dsc seed
// 9200102, turn 44. The last opponent was on 4, Ishkanah's drain counted
// four Spiders, and the bot cast Beast Whisperer instead.

// ishkanahKill is the bot's precombat main with Ishkanah and spiders
// Spider tokens, nine Swamps and two Forests, Beast Whisperer in hand, and seat 1 on
// life behind five walls. The drain is on offer at both opponents.
func ishkanahKill(t *testing.T, spiders, life int) aiseat.Input {
	t.Helper()
	ish := creature(cardID(1), 0, "Ishkanah, Grafwidow", 3, 5)
	ish.TypeLine = "Legendary Creature — Spider"
	ish.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: spiderDrain, ManaCost: "{6}{B}", TargetMode: "player",
		Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, LifeLossPerControlled: "spider"}),
	}}
	board := append([]protocol.CardView{ish}, swamps(9, 100)...)
	board = append(board, manaLand(cardID(120), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(121), 0, "Forest", "Basic Land — Forest", "{G}"))
	// Seat 1's walls stop the swing, so only the drain kills.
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
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bw)), newSeat(1), newSeat(2)},
		withBattlefield(board...), withTurn(44, 0, "precombat_main"))
	v.Seats[1].Life = life
	v.Seats[2].Life = 30
	cost := &legal.MoveCost{Mana: "{6}{B}"}
	return input(0, v, passMove(0),
		castMove(t, 0, bw.InstanceID, "Cast Beast Whisperer"),
		activateMove(t, 0, ish.InstanceID, spiderDrain, cost, playerTarget(2)),
		activateMove(t, 0, ish.InstanceID, spiderDrain, cost, playerTarget(1)))
}

func TestIshkanahsCountedDrainTakesTheLastLife(t *testing.T) {
	// #10204 (sink_over_line.go, under KillSinkFirst) takes the same sink first: off too.
	off := withConfig(func(c *heuristic.Config) { c.ActivationKills, c.KillSinkFirst = false, false })
	in := ishkanahKill(t, 3, 4)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != spiderDrain || !strings.Contains(d.Reason, "activation kill") ||
		!strings.Contains(string(in.Moves[d.Index].Params), seatID(1).String()) {
		t.Fatalf("seat 1 on 4 under a four-Spider drain: chose %q (%s); want the drain at seat 1", got, d.Reason)
	}
	if got := chose(t, in, decide(t, off, in)); got != "Cast Beast Whisperer" {
		t.Errorf("with the switch off it chose %q; the issue's move was Beast Whisperer", got)
	}
	// One life short: no kill, and the rule stays out of it.
	in = ishkanahKill(t, 3, 5)
	if d := decide(t, heuristic.New(), in); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("seat 1 on 5 under a four-Spider drain: %q", d.Reason)
	}
}

func TestBaselineLeavesActivationKillsOff(t *testing.T) {
	if heuristic.BaselineConfig().ActivationKills || !heuristic.DefaultConfig().ActivationKills {
		t.Error("ActivationKills: want on by default and off in the baseline")
	}
}
