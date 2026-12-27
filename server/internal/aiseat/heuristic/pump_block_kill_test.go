package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_block_kill_test.go pins #8583's Config.PumpKillsAfterBlocks
// (pump_block_kill.go): four seats, the bot on 40 with a Forest and Giant
// Growth, seat 1 attacking with a 3/3 and holding three cards.

func noPumpKillsAfterBlocks(c *heuristic.Config) { c.PumpKillsAfterBlocks = false }

// afterBlocksTable is the declare-blockers step after blocks, the bot with
// priority. wall is the bot's 2/4, blocking the Ogre when blocks is set.
// The moves are pass and Giant Growth on the Wall.
func afterBlocksTable(t *testing.T, blocks bool) aiseat.Input {
	t.Helper()
	ogre := creature(cardID(900), 1, "Ogre", 3, 3, tapped(), attacking(0))
	wallOpts := []cardOpt{}
	if blocks {
		wallOpts = append(wallOpts, blocking(ogre.InstanceID))
	}
	wall := creature(cardID(1), 0, "Wall", 2, 4, wallOpts...)
	gg := giantGrowth(cardID(90))
	gg.LegalTargets = &protocol.LegalTargetsView{Cards: []string{wall.InstanceID, ogre.InstanceID}}
	forest := land(cardID(91), 0, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
	})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(40)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(forest, ogre, wall), withTurn(9, 1, "declare_blockers"))
	return input(0, v, passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth targeting Wall", cardTarget(wall.InstanceID)))
}

// The row in #8583: the 2/4 lives anyway, and Giant Growth makes it a 5/7
// that kills the 3/3. With the switch off it passes, as before.
func TestAPumpThatMakesALivingBlockerKillIsCast(t *testing.T) {
	in := afterBlocksTable(t, true)
	if got := chose(t, in, decideWith(t, in, nil)); got != "Cast Giant Growth targeting Wall" {
		t.Errorf("the heuristic chose %q; Giant Growth makes the blocking 2/4 kill the 3/3", got)
	}
	if got := chose(t, in, decideWith(t, in, noPumpKillsAfterBlocks)); got != "Pass priority" {
		t.Errorf("switch off: the heuristic chose %q, want the old pass", got)
	}
}

// Control: the Wall is not blocking, so the pump kills nothing.
func TestNoPumpKillForACreatureNotBlocking(t *testing.T) {
	in := afterBlocksTable(t, false)
	if got := chose(t, in, decideWith(t, in, nil)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q with the Wall at home; nothing is killed", got)
	}
}

// Control: the bot is the attacker's controller. Its 3/3 is blocked by
// seat 1's 2/4, which would live; Giant Growth on the opposing Wall helps
// the defender, and the switch prices only the bot's own blocker.
func TestNoPumpKillForTheAttackersSide(t *testing.T) {
	ogre := creature(cardID(900), 0, "Ogre", 3, 3, tapped(), attacking(1))
	wall := creature(cardID(1), 1, "Wall", 2, 4, blocking(ogre.InstanceID))
	gg := giantGrowth(cardID(90))
	gg.LegalTargets = &protocol.LegalTargetsView{Cards: []string{wall.InstanceID, ogre.InstanceID}}
	forest := land(cardID(91), 0, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
	})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(40)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(forest, ogre, wall), withTurn(9, 0, "declare_blockers"))
	in := input(0, v, passMove(0), castMove(t, 0, gg.InstanceID, "Cast Giant Growth targeting Wall", cardTarget(wall.InstanceID)))
	if got := chose(t, in, decideWith(t, in, nil)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q: it pumped the opposing blocker", got)
	}
}

// BlockPumpKills now counts a blocker that lives anyway: the 2/4's block
// is priced as the kill Giant Growth makes.
func TestABlockThatLivesAnywayCountsThePumpKill(t *testing.T) {
	ogre := creature(cardID(900), 1, "Ogre", 3, 3, tapped(), attacking(0))
	wall := creature(cardID(1), 0, "Wall", 2, 4)
	gg := giantGrowth(cardID(90))
	gg.LegalTargets = &protocol.LegalTargetsView{Cards: []string{wall.InstanceID, ogre.InstanceID}}
	forest := land(cardID(91), 0, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
	})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(40)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(forest, ogre, wall), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, wall.InstanceID, ogre.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if d.Index != 0 || !strings.Contains(d.Reason, "kills with a pump in hand") {
		t.Errorf("chose %d (%s); want the block, priced on Giant Growth's kill", d.Index, d.Reason)
	}
	if d := decideWith(t, in, noPumpKillsAfterBlocks); strings.Contains(d.Reason, "kills with a pump in hand") {
		t.Errorf("switch off: %s; want the block priced without the pump", d.Reason)
	}
}
