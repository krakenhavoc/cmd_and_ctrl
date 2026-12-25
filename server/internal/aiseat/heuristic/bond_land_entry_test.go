package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bond_land_entry_test.go — #8246: a bond land's "enters tapped unless you
// have two or more opponents" is read by the opponents still in the game.
// bot124, seed 12400003 round 2: Morphic Pool, an untapped dual at a
// four-seat table, was never weighed as one.

func morphicPool(id string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = "Morphic Pool", "Land"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}, {Index: 1, TapCost: true, Produced: "{B}"}}
	c.Purpose = &protocol.PurposeView{LandEntryOpponentsAtLeast: 2}
	return c
}

// bondLandDrop is seat 0's turn-2 main with an Island out, `other` and
// Morphic Pool in hand beside a {1}{U} two-drop, and `alive` opponents
// still in the game.
func bondLandDrop(t *testing.T, p *heuristic.Policy, other protocol.CardView, alive int, twoDrop bool) string {
	t.Helper()
	pool := morphicPool(cardID(10))
	two := creature(cardID(12), 0, "Two-drop", 2, 2)
	two.ManaCost = "{1}{U}"
	island := land(cardID(20), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	island.ManaAbilities[0].Produced = "{U}"
	hand := []protocol.CardView{other, pool}
	if twoDrop {
		hand = append(hand, two)
	}
	seats := []protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)}
	for i := alive + 1; i < len(seats); i++ {
		seats[i].Eliminated = true
	}
	v := newView(seats, withBattlefield(island), withTurn(2, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), landMove(t, 0, other.InstanceID), landMove(t, 0, pool.InstanceID)}
	d := decide(t, p, input(0, v, moves...))
	if d.Index == 2 {
		return "Morphic Pool"
	}
	return moves[d.Index].Label + " / " + d.Reason
}

func TestBondLandIsTheUntappedDualAtAFullTable(t *testing.T) {
	temple := land(cardID(11), 0)
	temple.Name, temple.TypeLine = "Temple of Deceit", "Land"
	temple.ManaAbilities[0].Produced = "{U}"
	temple.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	off := withConfig(func(c *heuristic.Config) { c.BondLandEntry = false })
	// Nothing to cast: the tapped land goes now and the Pool waits.
	if got := bondLandDrop(t, off, temple, 3, false); got != "Morphic Pool" {
		t.Fatalf("back-out played %s; want it to reproduce Morphic Pool spent on an idle turn", got)
	}
	if got := bondLandDrop(t, heuristic.New(), temple, 3, false); got == "Morphic Pool" {
		t.Errorf("three opponents, nothing to cast: played Morphic Pool; want the tapped land first")
	}
	// A two-drop waiting: the Pool is the untapped land that casts it.
	if got := bondLandDrop(t, heuristic.New(), temple, 3, true); got != "Morphic Pool" {
		t.Errorf("three opponents, a two-drop: played %s; want Morphic Pool", got)
	}
	// Heads-up it enters tapped: the Island casts the two-drop now.
	island := land(cardID(11), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	island.ManaAbilities[0].Produced = "{U}"
	if got := bondLandDrop(t, heuristic.New(), island, 1, true); got == "Morphic Pool" {
		t.Errorf("one opponent: played Morphic Pool, which enters tapped; want the Island")
	}
}
