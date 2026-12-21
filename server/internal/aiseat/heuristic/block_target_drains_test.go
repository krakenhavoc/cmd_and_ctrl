package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_target_drains_test.go pins Config.BlockTargetDrains (#6791):
// Vito's "target opponent loses that much life" counts in the block's
// read of the combat when the bot is the only opponent it can pick, or
// when the drain would kill the bot.

func opposingVito(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Vito, Thorn of the Dusk Rose", 1, 3)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Vito, Thorn of the Dusk Rose — target opponent loses that much life",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
	return c
}

// targetDrainBlock is the Bears facing `power`-power lifelinkers (three
// of them) with Vito at home, at `life`; with oneVsOne the other two
// seats are out.
func targetDrainBlock(t *testing.T, life, power int, oneVsOne bool, tweak func(*heuristic.Config)) string {
	t.Helper()
	cards := []protocol.CardView{opposingVito(cardID(950), 1), creature(cardID(1), 0, "Grizzly Bears", 2, 2)}
	var moves []legal.Move
	var names []string
	for i := range 3 {
		a := lifelinker(cardID(900+i), 1, "Vampire", power, power)
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
		moves = append(moves, blockMove(t, 0, cardID(1), a.InstanceID))
		names = append(names, "Block Vampire")
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	s2, s3 := newSeat(2), newSeat(3)
	if oneVsOne {
		s2, s3 = newSeat(2, withEliminated()), newSeat(3, withEliminated())
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), s2, s3},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, moves...)
	d := decideWith(t, in, tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// 1v1 at 16: three 2/2 lifelinkers leave 10 by damage, and Vito takes 6
// more, so 4 is left: a desperate combat, and the Bears block.
func TestABlockCountsVitoWhenTheBotIsTheOnlyOpponent(t *testing.T) {
	if got := targetDrainBlock(t, 16, 2, true, nil); got != "Block Vampire" {
		t.Fatalf("chose %q; want the Bears to block", got)
	}
	if got := targetDrainBlock(t, 16, 2, true, func(c *heuristic.Config) { c.BlockTargetDrains = false }); got != "No blocks" {
		t.Fatalf("with BlockTargetDrains off chose %q; want the old No blocks", got)
	}
	// With two other opponents to pick, 4 left is no kill: not counted.
	if got := targetDrainBlock(t, 16, 2, false, nil); got != "No blocks" {
		t.Fatalf("four seats chose %q; want No blocks", got)
	}
}

// Four seats at 18: three 3/3 lifelinkers leave 9, and Vito's 9 more
// kill, so its controller picks the bot and the Bears block.
func TestABlockCountsVitoWhenItsDrainKills(t *testing.T) {
	if got := targetDrainBlock(t, 18, 3, false, nil); got != "Block Vampire" {
		t.Fatalf("chose %q; want the Bears to block", got)
	}
	if got := targetDrainBlock(t, 18, 3, false, func(c *heuristic.Config) { c.BlockTargetDrains = false }); got != "No blocks" {
		t.Fatalf("with BlockTargetDrains off chose %q; want the old No blocks", got)
	}
}
