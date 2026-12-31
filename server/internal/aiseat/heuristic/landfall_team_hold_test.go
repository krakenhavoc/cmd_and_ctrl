package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_team_hold_test.go is #10381's Config.ReleaseBeforeLandfallTeam:
// held removal at a landfall payoff that grows its controller's board is
// cast before the land comes.

const terminateAvenger = "Cast Terminate targeting Avenger of Zendikar"

// avengerWindow is seed 16120003's round 13: golgari-reanimator (seat 1)
// has Avenger of Zendikar and ten 0/1 Plants in step, with landsPlayed
// lands played; the bot (seat 0, 5 life) holds Terminate with two
// untapped Swamps. landfall is the Avenger's landfall row; with growth
// false it is a row that only gains life.
func avengerWindow(t *testing.T, step string, landsPlayed int, growth bool) aiseat.Input {
	t.Helper()
	avenger := creature(cardID(1), 1, "Avenger of Zendikar", 5, 5)
	avenger.ManaCost = "{5}{G}{G}"
	avenger.TypeLine = "Creature — Elemental"
	payoff := &protocol.LandfallPayoffView{TeamCounters: 1, TeamSubtype: "Plant"}
	if !growth {
		payoff = &protocol.LandfallPayoffView{LifeGain: 2}
	}
	avenger.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Landfall",
		Purpose: &protocol.PurposeView{LandfallPayoff: payoff},
	}}
	board := []protocol.CardView{avenger}
	for i := range 10 {
		p := creature(cardID(40+i), 1, "Plant", 0, 1)
		p.TypeLine = "Token Creature — Plant"
		board = append(board, p)
	}
	board = append(board, swamps(2, 100)...)
	board = append(board, manaLands(6, 1, 110)...)
	term := removalSpell(cardID(20), "Terminate", "{B}", "creature", nil)
	opp := newSeat(1, withLife(30), withHandCount(3))
	opp.LandDropsPerTurn, opp.LandsPlayedThisTurn = 1, landsPlayed
	me := newSeat(0, withLife(5), withHand(term))
	me.LandDropsPerTurn = 1
	v := newView([]protocol.PlayerView{me, opp}, withBattlefield(board...), withTurn(26, 1, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, term.InstanceID, terminateAvenger, map[string]string{"kind": "card", "id": avenger.InstanceID}))
}

// In its controller's turn with a land drop left, the Avenger dies
// before the land puts a counter on each Plant.
func TestHeldRemovalKillsTheAvengerBeforeTheLandDrop(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.ReleaseBeforeLandfallTeam = false })
	for _, step := range []string{"upkeep", "precombat_main", "postcombat_main"} {
		in := avengerWindow(t, step, 0, true)
		if got := chose(t, in, decide(t, off, in)); got == terminateAvenger {
			t.Fatalf("%s: with the switch off chose %q; the test no longer shows the hold", step, got)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != terminateAvenger {
			t.Errorf("%s: chose %q, want Terminate at the Avenger before the land drop", step, got)
		}
	}
}

// The hold stands with the land drop spent and at a payoff whose
// landfall grows nothing.
func TestHeldRemovalAtTheAvengerKeepsItsHold(t *testing.T) {
	for _, c := range []struct {
		name   string
		step   string
		lands  int
		growth bool
	}{
		{"land drop spent", "precombat_main", 1, true},
		{"life-gain landfall", "precombat_main", 0, false},
	} {
		in := avengerWindow(t, c.step, c.lands, c.growth)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == terminateAvenger {
			t.Errorf("%s: chose %q, want the hold kept", c.name, got)
		}
	}
}
