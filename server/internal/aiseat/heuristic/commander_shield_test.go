package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_shield_test.go is #7116's Config.HoldCommanderShields
// (commander_shield.go).

func shieldLifeOnly() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HoldCommanderShields = false })
}

// squire is Selfless Squire as the catalog declares it.
func squire(id string) protocol.CardView {
	c := creature(id, 0, "Selfless Squire", 1, 1, keywords("flash"))
	c.ManaCost = "{3}{R}"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent", "makes_blocker"}, ShieldsController: true}
	return c
}

// morskaTable is 54206 A T8 cut down: 17 life, cmdr commander damage from
// Morska (7/8, unblockable), Selfless Squire and a six-drop in hand, and
// six lands.
func morskaTable(t *testing.T, step string, active, cmdr int) aiseat.Input {
	t.Helper()
	morska := creature(cardID(1), 1, "Morska, Undersea Sleuth", 7, 8)
	morska.IsCommander = true
	morska.Restrictions = []string{"cant_be_blocked"}
	life := 17
	if active == 1 {
		morska.AttackingTarget = seatID(0).String()
	}
	big := creature(cardID(21), 0, "Endbringer", 5, 5)
	big.ManaCost = "{6}"
	me := newSeat(0, withLife(life), withHand(squire(cardID(20)), big))
	me.CommanderDamage = map[string]int{morska.InstanceID: cmdr}
	v := newView([]protocol.PlayerView{me, newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{morska}, manaLands(6, 0, 100)...)...),
		withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	if active == 1 {
		return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Selfless Squire"))
	}
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Selfless Squire"), castMove(t, 0, cardID(21), "Cast Endbringer"))
}

// 54206 A, T8: the next hit is the 21st point, and the bot tapped out.
func TestShieldIsHeldAgainstCommanderDamage(t *testing.T) {
	in := morskaTable(t, "precombat_main", 0, 14)
	if got := chose(t, in, decide(t, shieldLifeOnly(), in)); got != "Cast Endbringer" {
		t.Fatalf("with HoldCommanderShields off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Selfless Squire") {
		t.Errorf("chose %q (%q), want to hold Selfless Squire's mana", got, d.Reason)
	}
	safe := morskaTable(t, "precombat_main", 0, 7)
	if got := chose(t, safe, decide(t, heuristic.New(), safe)); got != "Cast Endbringer" {
		t.Errorf("at 7 commander damage chose %q, want Endbringer: the next hit does not kill", got)
	}
}

// And the held Squire is cast when the hit comes, not held past it.
func TestFlashShieldIsCastAgainstTheLethalHit(t *testing.T) {
	for _, step := range []string{"declare_attackers", "declare_blockers"} {
		in := morskaTable(t, step, 1, 14)
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Cast Selfless Squire" {
			t.Errorf("%s: chose %q (%q), want Selfless Squire", step, got, d.Reason)
		}
	}
	in := morskaTable(t, "declare_blockers", 1, 14)
	if got := chose(t, in, decide(t, shieldLifeOnly(), in)); got != "Pass priority" {
		t.Errorf("with HoldCommanderShields off chose %q; the test no longer shows the difference", got)
	}
}
