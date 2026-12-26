package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_hold_cleanup_test.go is #8505 (judged95, seed 9510102 round 7):
// simic-ramp held Krosan Grip and Counterspell on Forest, three Islands
// and Strip Mine. The hold's pass cast Delighted Halfling ({G}) "discarded
// at cleanup otherwise". The Forest, the only green, paid for it, so the
// Grip was stranded, and the Halfling made nothing that turn (CR 302.6).
// Config.CleanupRockKeepsHold checks the held cards' colours on that path
// too, and doesn't count a summoning-sick dork's mana.

// halflingHoldTable is the window cut down: the bot's second main phase,
// `lands` untapped, Beast Within held at an opposing 5/5, and Delighted
// Halfling in a hand of ten. The rest are Divinations, each kept over the
// Halfling, so the cleanup would discard it.
func halflingHoldTable(t *testing.T, lands ...protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 5, 5)
	beast := spell(cardID(20), 0, "Beast Within", "{2}{G}")
	beast.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	halfling := creature(cardID(21), 0, "Delighted Halfling", 1, 2, func(c *protocol.CardView) {
		c.ManaCost = "{G}"
		c.TypeLine = "Creature — Halfling Citizen"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	})
	hand := []protocol.CardView{beast, halfling}
	for i := 0; len(hand) < 10; i++ {
		hand = append(hand, spell(cardID(40+i), 0, "Divination", "{2}{U}"))
	}
	bf := append([]protocol.CardView{ogre}, lands...)
	for i := range 6 {
		bf = append(bf, basicOf(cardID(110+i), "Island", "{U}"))
		bf[len(bf)-1].Tapped = true
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(26, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	label := "Cast Delighted Halfling"
	return input(0, v, passMove(0), castMove(t, 0, halfling.InstanceID, label),
		castMove(t, 0, beast.InstanceID, "Beast Within the Ogre", cardTarget(ogre.InstanceID))), label
}

func cleanupRockCountsOnly() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CleanupRockKeepsHold = false
	return heuristic.NewWithConfig(c)
}

// Forest and two Islands: the Halfling takes the only green, and Beast
// Within can't be cast. By count, 3 − 1 + 1 cleared the reserve of 3.
func TestAHalflingTheCleanupWouldDiscardKeepsTheHeldGreen(t *testing.T) {
	in, label := halflingHoldTable(t, basicOf(cardID(100), "Forest", "{G}"),
		basicOf(cardID(101), "Island", "{U}"), basicOf(cardID(102), "Island", "{U}"))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == label {
		t.Errorf("the heuristic cast %q (%s): the Forest pays for it, and Beast Within is left without green", label, d.Reason)
	}
	if d := decide(t, cleanupRockCountsOnly(), in); chose(t, in, d) != label {
		t.Errorf("with CleanupRockKeepsHold off the heuristic chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
}

// Two Forests and an Island: the colours survive the Halfling, but it
// makes no mana this turn, so two lands are left for a three-mana hold.
func TestASummoningSickDorkAddsNothingToTheReserve(t *testing.T) {
	in, label := halflingHoldTable(t, basicOf(cardID(100), "Forest", "{G}"),
		basicOf(cardID(101), "Forest", "{G}"), basicOf(cardID(102), "Island", "{U}"))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == label {
		t.Errorf("the heuristic cast %q (%s): it can't tap this turn, so Beast Within is one short", label, d.Reason)
	}
	if d := decide(t, cleanupRockCountsOnly(), in); chose(t, in, d) != label {
		t.Errorf("with CleanupRockKeepsHold off the heuristic chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
}

// Four lands with two Forests: the Halfling and Beast Within both fit, so
// the dork that the cleanup would discard is still cast.
func TestAHalflingThatLeavesTheHoldIsStillCast(t *testing.T) {
	in, label := halflingHoldTable(t, basicOf(cardID(100), "Forest", "{G}"),
		basicOf(cardID(101), "Forest", "{G}"), basicOf(cardID(102), "Island", "{U}"), basicOf(cardID(103), "Island", "{U}"))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
		t.Errorf("the heuristic chose %q (%s), want %q: four lands pay for it and still hold Beast Within", chose(t, in, d), d.Reason, label)
	}
}
