package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_pumps_test.go pins #9101's Config.ActivatedSelfPumps
// (self_pumps.go): a creature's own firebreathing in the all-in kill
// check.

// homeShivan is a seat-0 Shivan Dragon that can attack, with its
// firebreathing row as the catalog declares it.
func homeShivan(id string) protocol.CardView {
	c := shivanDragon(id)
	c.AttackingTarget, c.Tapped = "", false
	c.Abilities = append(c.Abilities, "flying")
	return c
}

// shivanAtHome is bot251's seed 25100007, round 9, Goblin Rush's
// declare-attackers step: the bot on 4 with an untapped Shivan Dragon and
// three untapped `land`s of six (it cast Raging Redcap with the rest),
// the opponent on 6 behind one untapped Llanowar Elves and four tapped
// creatures that attacked last turn.
func shivanAtHome(t *testing.T, land func(i int) protocol.CardView) aiseat.Input {
	t.Helper()
	src := cardID(1)
	bf := []protocol.CardView{homeShivan(src), creature(cardID(2), 0, "Raging Redcap", 1, 2, sick(), keywords("double strike"))}
	for i := range 6 {
		l := land(90 + i)
		l.Tapped = i >= 3
		bf = append(bf, l)
	}
	bf = append(bf,
		creature(cardID(20), 1, "Llanowar Elves", 1, 1),
		creature(cardID(21), 1, "Dwynen's Elite", 2, 2, tapped()),
		creature(cardID(22), 1, "Dwynen's Elite", 2, 2, tapped()),
		creature(cardID(23), 1, "Elf Warrior", 1, 1, tapped()),
		creature(cardID(24), 1, "Elf Warrior", 1, 1, tapped()))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1, withLife(6))},
		withBattlefield(bf...), withTurn(9, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, src, 1))
}

func mountainAt(i int) protocol.CardView {
	return manaLand(cardID(i), 0, "Mountain", "Basic Land — Mountain", "{R}")
}

// Three Mountains firebreathe the Dragon to 8 in the air at a seat on 6:
// the bot attacks for the kill. Read at 5 power it kept the Dragon home.
func TestFirebreathingCountsInTheKill(t *testing.T) {
	in := shivanAtHome(t, mountainAt)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") || !strings.Contains(d.Reason, "kill") {
		t.Fatalf("decided %q (%s); 5 + 3 firebreaths is 8 at a seat on 6, want the kill", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.ActivatedSelfPumps = false })
	if got := chose(t, in, off); strings.Contains(off.Reason, "kill") {
		t.Fatalf("switch off: decided %q (%s); the test no longer shows #9101", got, off.Reason)
	}
}

// The same board with Forests: no red source pays {R}, so the Dragon is
// 5 power at 6 life and there is no kill to read.
func TestFirebreathingNeedsItsColour(t *testing.T) {
	forest := func(i int) protocol.CardView {
		return manaLand(cardID(i), 0, "Forest", "Basic Land — Forest", "{G}")
	}
	in := shivanAtHome(t, forest)
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "kill") {
		t.Fatalf("decided %q (%s); Forests can't pay {R}, so there is no kill", chose(t, in, d), d.Reason)
	}
}

// Three Mountains are 8 at a seat on 9: the pump is counted only as often as
// the mana pays for it.
func TestFirebreathingCountsOnlyWhatTheManaPays(t *testing.T) {
	in := shivanAtHome(t, mountainAt)
	in.View.Seats[1].Life = 9
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "kill") {
		t.Fatalf("decided %q (%s); 5 + 3 is 8 at a seat on 9, no kill", chose(t, in, d), d.Reason)
	}
}

// A flier that blocks: the opponent's untapped reach creature stops the
// Dragon, so the pump kills nothing.
func TestFirebreathingIsBlocked(t *testing.T) {
	in := shivanAtHome(t, mountainAt)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, creature(cardID(25), 1, "Druid of the Cowl", 1, 3, keywords("reach")))
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "kill") {
		t.Fatalf("decided %q (%s); Druid of the Cowl blocks the Dragon, no kill", chose(t, in, d), d.Reason)
	}
}

// The precombat main phase is outside the window: the mana may still go
// to a spell.
func TestFirebreathingWaitsForCombat(t *testing.T) {
	in := shivanAtHome(t, mountainAt)
	in.View.Turn.Step = "precombat_main"
	in.Moves = []legal.Move{passMove(0)}
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "kill") {
		t.Fatalf("precombat main: %s", d.Reason)
	}
}

func TestActivatedSelfPumpsIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().ActivatedSelfPumps {
		t.Fatal("DefaultConfig().ActivatedSelfPumps is off")
	}
	if heuristic.BaselineConfig().ActivatedSelfPumps {
		t.Fatal("BaselineConfig().ActivatedSelfPumps is on")
	}
}
