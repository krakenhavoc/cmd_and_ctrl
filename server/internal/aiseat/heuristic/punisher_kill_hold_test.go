package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// punisher_kill_hold_test.go pins #10146's Config.ReleasePunisherKill:
// removal at an opposing Aurelia is not held when the Aurelias' attack
// triggers kill the bot.

func noReleasePunisherKill() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ReleasePunisherKill = false
	return heuristic.NewWithConfig(c)
}

// aureliaTable is judged139's seed 13910301 round 9 cut down: the bot's
// own main phase at `life` on three Forests, Beast Within held at seat 1's
// Aurelia, a three-mana 5/5 that would tap it out (worth more than
// half of Beast Within, less than all of it), a second Aurelia
// under seat 2, and seat 3 with `spirits` creatures to attack with.
func aureliaTable(t *testing.T, life, spirits int) aiseat.Input {
	t.Helper()
	a1 := aurelia(cardID(1), 1)
	a2 := aurelia(cardID(2), 2)
	within := spell(cardID(20), 0, "Beast Within", "{2}{G}")
	within.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	body := creature(cardID(21), 0, "Craw Wurm", 5, 5)
	body.ManaCost = "{2}{G}"
	bf := []protocol.CardView{a1, a2}
	for i := 0; i < spirits; i++ {
		bf = append(bf, creature(cardID(40+i), 3, "Spirit", 1, 1))
	}
	for i := 0; i < 3; i++ {
		bf = append(bf, manaLand(cardID(100+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withLife(life), withHand(within, body)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(2)),
		},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Beast Within Aurelia", cardTarget(a1.InstanceID)),
		castMove(t, 0, cardID(21), "Cast Craw Wurm"))
}

// At 6 life, the next five-creature attack sets off both Aurelias for 6.
// In the game the bot tapped out for Tireless Provisioner and died to the
// triggers. Now Beast Within is cast at Aurelia in the bot's own turn.
func TestRemovalAtALethalAureliaIsNotHeld(t *testing.T) {
	in := aureliaTable(t, 6, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Beast Within Aurelia" {
		t.Errorf("chose %q, want Beast Within cast at Aurelia now", got)
	}
	if got := chose(t, in, decide(t, noReleasePunisherKill(), in)); got != "Cast Craw Wurm" {
		t.Errorf("with ReleasePunisherKill off chose %q; the test no longer shows the difference", got)
	}
}

// With four creatures at seat 3 no attack sets the triggers off: the
// hold is worth its usual share, and the creature is cast.
func TestRemovalAtAureliaWithNoFifthAttackerIsHeld(t *testing.T) {
	in := aureliaTable(t, 6, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Craw Wurm" {
		t.Errorf("chose %q, want the creature: no opponent can attack with five", got)
	}
}

// At 7 life the two triggers deal 6 and don't kill: the usual share.
func TestRemovalAtAureliaAboveItsDamageIsHeld(t *testing.T) {
	in := aureliaTable(t, 7, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Craw Wurm" {
		t.Errorf("chose %q, want the creature: the triggers' 6 don't kill at 7", got)
	}
}
