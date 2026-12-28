package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_draw_hold_test.go is #9300: Lifestream's Blessing declares its
// draw count (DrawsCounted "greatest_power"), so HoldDrawsForEndStep
// holds it like any other draw instant. With no draw declared it was
// cast in the bot's own main phase at a flat price (seed 2590101,
// turn 3).

// lifestreamTable is seat 0 in its own precombat main, the land drop
// made, with Lifestream's Blessing (as the catalog declares it, or with
// counted false as it was before #9300), six untapped Mountains and a
// 4/4, against three opponents with cards in hand.
func lifestreamTable(t *testing.T, counted bool) (*protocol.GameView, []string) {
	t.Helper()
	c := spell(cardID(20), 0, "Lifestream's Blessing", "{4}{R}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"value"}}
	if counted {
		c.Purpose.DrawsCounted = "greatest_power"
	}
	ogre := creature(cardID(30), 0, "Ogre", 4, 4)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(c), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(manaLands(6, 0, 100), ogre)...),
		withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return &v, []string{c.InstanceID}
}

func TestCountedDrawInstantWaitsForTheEndStep(t *testing.T) {
	v, ids := lifestreamTable(t, true)
	in := input(0, *v, passMove(0), castMove(t, 0, ids[0], "Cast Lifestream's Blessing"))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
		t.Errorf("chose %q (%q), want a pass that holds Lifestream's Blessing for the end step", got, d.Reason)
	}
	if got := chose(t, in, decide(t, noEOTDraws(), in)); got == "Pass priority" {
		t.Errorf("with HoldDrawsForEndStep off the heuristic passed; the test no longer shows the hold")
	}
	// Declared with no count, as before #9300, it is cast now.
	v, ids = lifestreamTable(t, false)
	in = input(0, *v, passMove(0), castMove(t, 0, ids[0], "Cast Lifestream's Blessing"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Lifestream's Blessing" {
		t.Errorf("with no draw declared the heuristic chose %q; the test no longer shows what #9300 changed", got)
	}
}
