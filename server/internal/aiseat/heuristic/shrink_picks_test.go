package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shrink_picks_test.go is #6699's Config.PriceShrinkPicks: Plague
// Belcher's two -1/-1 counters go where they cost least, not on the
// cheapest creature they kill.

func noShrinkPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceShrinkPicks = false
	return heuristic.NewWithConfig(c)
}

func belcherView(bf ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "belcher", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature you control",
			Source:          cardID(1),
			SharedTargetKey: cardID(1) + "|triggered|0|Plague Belcher — put two -1/-1 counters on target creature you control|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Harmful: true},
		}))
}

// judged-33345d1b-1516-s2: two counters kill Blood Artist, and its
// drain engine with it, where a 0/8 wall only shrinks to a 0/6. The old
// price gave up the cheaper Blood Artist.
func TestPlagueBelchersCountersGoWhereTheyCostLeast(t *testing.T) {
	belcher := creature(cardID(1), 0, "Plague Belcher", 5, 4, func(c *protocol.CardView) { c.ManaCost = "{2}{B}" })
	wall := creature(cardID(3), 0, "Wall of Stone", 0, 8, func(c *protocol.CardView) {
		c.ManaCost = "{1}{R}{R}"
		c.Abilities = []string{"defender"}
	})
	artist := creature(cardID(2), 0, "Blood Artist", 0, 1, func(c *protocol.CardView) {
		c.ManaCost = "{1}{B}"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Drain 1", Purpose: &protocol.PurposeView{
			DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1,
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}},
		}}}
	})
	in := input(0, belcherView(belcher, artist, wall),
		choiceMove(t, 0, "belcher", "counters on the wall", map[string]any{"target": cardTarget(wall.InstanceID)}),
		choiceMove(t, 0, "belcher", "counters on Blood Artist", map[string]any{"target": cardTarget(artist.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "counters on the wall" {
		t.Errorf("the heuristic chose %q, want the wall, which survives", got)
	}
	if got := chose(t, in, decide(t, noShrinkPicks(), in)); got != "counters on Blood Artist" {
		t.Errorf("with PriceShrinkPicks off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
