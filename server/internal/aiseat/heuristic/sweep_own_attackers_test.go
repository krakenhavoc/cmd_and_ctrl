package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_own_attackers_test.go is Config.SweepSparesOwnAttackers (#10401):
// 2HG seed 61961703, team 1's turn 7, in small. The bot is on 1 life and
// has attacked with Benthic Anomaly (7/8) and Typhoid Rats (3/5); the
// opponent has three untapped 2/2 flying Drakes, which kill it next turn,
// and a 2/2 that could block. Evacuation (an instant that returns every
// creature) would bounce the attackers too, so it waits for the
// opponent's combat.

func evacuation(id string, opponentsOnly bool) protocol.CardView {
	c := spell(id, 0, "Evacuation", "{3}{U}{U}")
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "bounce", OpponentsOnly: opponentsOnly}}
	return c
}

func evacuationInput(t *testing.T, opponentsOnly bool) aiseat.Input {
	t.Helper()
	ev := evacuation(cardID(40), opponentsOnly)
	attackers := []protocol.CardView{
		creature(cardID(10), 0, "Benthic Anomaly", 7, 8),
		creature(cardID(11), 0, "Typhoid Rats", 3, 5),
	}
	for i := range attackers {
		attackers[i].Tapped = true
		attackers[i].AttackingTarget = seatID(1).String()
	}
	var theirs []protocol.CardView
	for i := range 3 {
		d := creature(cardID(20+i), 1, "Drake", 2, 2)
		d.Abilities = []string{"flying"}
		theirs = append(theirs, d)
	}
	theirs = append(theirs, creature(cardID(25), 1, "Morbid Opportunist", 1, 3))
	bf := append(append(manaLands(5, 0, 100), attackers...), theirs...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(1), withHand(ev)), newSeat(1, withLife(16), withHandCount(2))},
		withBattlefield(bf...), withTurn(7, 0, "declare_attackers"))
	return input(0, v, passMove(0), castMove(t, 0, ev.InstanceID, "Cast Evacuation"))
}

func TestEvacuationWaitsForTheOpponentsCombatAfterTheBotAttacks(t *testing.T) {
	in := evacuationInput(t, false)
	off := withConfig(func(c *heuristic.Config) { c.SweepSparesOwnAttackers = false })
	if d := decide(t, off, in); chose(t, in, d) != "Cast Evacuation" || !strings.Contains(d.Reason, "stops the attack that kills me next") {
		t.Fatalf("switch off chose %q (%s): the test shows nothing", chose(t, in, d), d.Reason)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%s), want Evacuation held for the opponent's combat", chose(t, in, d), d.Reason)
	}
}

// A sweep that spares the bot's attackers clears the blocker for them,
// and is cast as before.
func TestASweepThatSparesTheAttackersStillGoesInOwnCombat(t *testing.T) {
	in := evacuationInput(t, true)
	d := decide(t, heuristic.New(), in)
	off := withConfig(func(c *heuristic.Config) { c.SweepSparesOwnAttackers = false })
	if on, was := chose(t, in, d), chose(t, in, decide(t, off, in)); on != was || !strings.Contains(on, "Evacuation") {
		t.Errorf("opponents-only sweep: chose %q (%s), switch off %q; want it cast either way", on, d.Reason, was)
	}
}

func TestSweepSparesOwnAttackersIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().SweepSparesOwnAttackers || heuristic.BaselineConfig().SweepSparesOwnAttackers {
		t.Error("SweepSparesOwnAttackers: want on in DefaultConfig and off in BaselineConfig")
	}
}
