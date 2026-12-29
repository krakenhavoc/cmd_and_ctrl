package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_death_cost_net_test.go pins #10046: when the death-trigger loss a
// block adds is no more than the damage it stops, only the difference is
// charged (decideBlock's deathCost after netOfDeaths).

// attackingBloodArtist is an attacking death drainer: whenever it or another
// creature dies, each opponent loses 1 life.
func attackingBloodArtist(id string) protocol.CardView {
	c := creature(id, 1, "Blood Artist", 2, 3)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Blood Artist",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1}}}
	return c
}

// Seed 31610400's game c93f5ed5, turn 9, cut down: the bot on 4, Blood
// Artist (2/3) attacking it, a second drainer (Cruel Celebrant) at home,
// and Jegantha (5/5) free to block. Blocking kills Blood Artist and
// Jegantha lives. It stops 2 damage, and the two drains its death sets
// off take 2, so the bot ends on 2 either way, with Blood Artist gone.
// The 2 drains were charged in full after the 2 saved had already been
// netted to nothing, and the bot left Blood Artist unblocked.
func TestAFreeKillWhoseDeathDrainsNetOutIsTaken(t *testing.T) {
	jegantha := creature(cardID(1), 0, "Jegantha, the Wellspring", 5, 5)
	jegantha.ManaCost = "{4}{R/G}"
	b := blockTable{
		life:      4,
		attackers: []protocol.CardView{attackingBloodArtist(cardID(900))},
		blockers:  []protocol.CardView{jegantha},
		others:    []protocol.CardView{deathDrainer(cardID(950), "Cruel Celebrant", 1)},
	}
	if got := b.decide(t, nil); got != "Block Blood Artist with Jegantha, the Wellspring" {
		t.Fatalf("chose %q; want Blood Artist blocked: the kill costs no net life", got)
	}
}

// A block whose deaths still cost more than it stops is charged the
// rest. The Warrior's chump saves 2 and its death drains 3, so it is not
// made at 9 life.
func TestAChumpWhoseDrainsCostMoreThanItSavesIsNotMade(t *testing.T) {
	b := blockTable{
		life:      9,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Ogre", 2, 5)},
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
		others:    []protocol.CardView{deathDrainer(cardID(950), "Drainer", 3)},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("chose %q; want No blocks: the chump's death drains 3 to save 2", got)
	}
}
