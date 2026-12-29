package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chip_bar_held_gap_test.go is #9955's Config.ChipBarHeldGap. judged127,
// seed 12710200, turn 7: at 48 life the bot cast Swords to Plowshares at an
// attacking 3/3 (+3.74, its hit 0.36) with Aetherborn Marauder (+6.91) held.

func noChipGap() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ChipBarHeldGap = false
	return heuristic.NewWithConfig(c)
}

// gapTable: seat 1 attacks the bot (on life) with a 3/3 Merfolk; its 4/4
// flying Marauder stays home, held for a later window. The bot holds
// Mortify. The Marauder is worth more than the Merfolk, but less than
// InCombatPickRatio times it, so bestPickOf leaves the cast alone.
func gapTable(t *testing.T, life int, withMarauder bool) aiseat.Input {
	t.Helper()
	atk := creature(cardID(3), 1, "Merfolk", 3, 3, func(c *protocol.CardView) {
		c.AttackingTarget, c.AttackingTargetKind = seatID(0).String(), "player"
	})
	home := creature(cardID(1), 1, "Marauder", 4, 4, func(c *protocol.CardView) {
		c.ManaCost = "{1}{B}{B}"
		c.Abilities = []string{"flying"}
	})
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{home, atk}, manaLands(3, 0, 100)...)...),
		withTurn(9, 1, "declare_attackers"),
	)
	v.Turn.PriorityHolder = 0
	v.Seats[0].Life = life
	moves := []legal.Move{passMove(0)}
	if withMarauder {
		moves = append(moves, castMove(t, 0, mine, "Mortify the Marauder", cardTarget(home.InstanceID)))
	}
	moves = append(moves, castMove(t, 0, mine, "Mortify the Merfolk", cardTarget(atk.InstanceID)))
	return input(0, v, moves...)
}

// A 3/3 at 48 life, the Dragon held: the card waits for the Dragon.
func TestAChipAttackUnderTheHeldGapKeepsTheCard(t *testing.T) {
	in := gapTable(t, 48, true)
	if got := chose(t, in, decide(t, noChipGap(), in)); got != "Mortify the Merfolk" {
		t.Fatalf("with the switch off the heuristic chose %q, want the Merfolk: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%q), want a pass that keeps Mortify for the Dragon", chose(t, in, d), d.Reason)
	}
}

// The same attack at 8 life costs more than the bar: it is answered.
func TestAHitOverTheHeldGapIsAnswered(t *testing.T) {
	in := gapTable(t, 8, true)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Mortify the Merfolk" {
		t.Errorf("chose %q (%q), want the Merfolk", chose(t, in, d), d.Reason)
	}
}

// With no better pick held the bar stays PassThreshold: a 3/3 at 48 life
// with nothing else on offer is answered, as #7608 has it.
func TestAChipBarWithoutABetterPickIsPassThreshold(t *testing.T) {
	in := gapTable(t, 48, false)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Mortify the Merfolk" {
		t.Errorf("chose %q (%q), want the Merfolk", chose(t, in, d), d.Reason)
	}
}
