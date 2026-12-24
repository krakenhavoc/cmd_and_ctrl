package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// punisher_pick_test.go is #7828's Config.PunisherPickAtBest.

func noPunisherPickAtBest() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PunisherPickAtBest = false
	return heuristic.NewWithConfig(c)
}

// punisherUpkeep is the bot's own upkeep at life, holding Mortify, with
// seat 1's Scrawling Crawler (1 life a draw) and, when big is set, seat
// 1's 8/8 flier beside it: seed 600027's T7 shape, Stroke of Midnight at
// the Crawler with Avenger of Zendikar on the table.
func punisherUpkeep(t *testing.T, life int, big bool) (aiseat.Input, string, string) {
	t.Helper()
	crawler := creature(cardID(1), 1, "Scrawling Crawler", 3, 2, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{
			Kind:    "triggered",
			Label:   "Whenever an opponent draws a card, that player loses 1 life",
			Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1},
		}}
	})
	battlefield := append([]protocol.CardView{crawler}, manaLands(3, 0, 100)...)
	mine := cardID(20)
	var dragon protocol.CardView
	if big {
		dragon = creature(cardID(2), 1, "Dragon", 8, 8, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
		battlefield = append(battlefield, dragon)
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(myMortify(mine))), newSeat(1, withHandCount(5))},
		withBattlefield(battlefield...),
		withTurn(9, 0, "upkeep"),
	)
	crawlerCast := castMove(t, 0, mine, "Mortify the Crawler", cardTarget(crawler.InstanceID))
	if !big {
		return input(0, v, passMove(0), crawlerCast), "Mortify the Crawler", ""
	}
	in := input(0, v, passMove(0), crawlerCast, castMove(t, 0, mine, "Mortify the Dragon", cardTarget(dragon.InstanceID)))
	return in, "Mortify the Crawler", "Mortify the Dragon"
}

// At 26 life the Crawler's draw costs 1 life, and the same Mortify has
// an 8/8 flier to kill: the card goes at the flier.
func TestUpkeepPunisherCastGoesAtAFarBetterPick(t *testing.T) {
	in, crawler, dragon := punisherUpkeep(t, 26, true)
	if got := chose(t, in, decide(t, noPunisherPickAtBest(), in)); got != crawler {
		t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, crawler)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != dragon {
		t.Errorf("chose %q (%q), want %q", got, d.Reason, dragon)
	}
	if heuristic.BaselineConfig().PunisherPickAtBest {
		t.Fatal("baseline must cast at the punisher as before")
	}
}

// The guards: with no other pick, and when the draw's life is all the
// bot has, the Crawler is still killed in the upkeep (#6626).
func TestUpkeepPunisherPickStillCastsAlone(t *testing.T) {
	for _, tc := range []struct {
		name string
		life int
		big  bool
	}{
		{"the only pick", 26, false},
		{"the draw kills the bot", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, crawler, _ := punisherUpkeep(t, tc.life, tc.big)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != crawler {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, crawler)
			}
		})
	}
}
