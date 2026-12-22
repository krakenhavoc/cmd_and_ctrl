package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_double_strike_test.go pins Config.BlockDoubleStrike
// (block_double_strike.go) on a board cut down from blocks1's t08w07
// (seed 141807): Aurelia, the Law Above, a double-striking flier no one
// can block, and a 3/3 first-strike Knight come at the bot on 18. That
// is 15, not 9, and Stella Lee (2/4) blocks the Knight for free.
func TestABlockCountsTheDoubleStrikersSecondHit(t *testing.T) {
	aurelia := creature(cardID(900), 1, "Aurelia, the Law Above", 6, 6)
	aurelia.Abilities = []string{"flying", "double strike"}
	knight := creature(cardID(901), 1, "Knight of the White Orchid", 3, 3)
	knight.Abilities = []string{"first strike"}
	stella := creature(cardID(1), 0, "Stella Lee, Wild Card", 2, 4)
	stella.IsCommander = true
	b := blockTable{
		life:      18,
		attackers: []protocol.CardView{knight, aurelia},
		blockers:  []protocol.CardView{stella},
		opp:       []seatOpt{withHandCount(1)},
	}
	b.others = append(b.others, land(cardID(800), 1), land(cardID(801), 1))
	// Stella can block only the Knight: the flier is not offered.
	if got := b.decideKnightOnly(t, nil); got != "Block Knight of the White Orchid with Stella Lee, Wild Card" {
		t.Fatalf("18 life, 15 coming: chose %q; want Stella on the Knight", got)
	}
	if got := b.decideKnightOnly(t, func(c *heuristic.Config) { c.BlockDoubleStrike, c.BlockFreeSurvivors = false, false }); got != "No blocks" {
		t.Fatalf("switch off (reads 9): chose %q; want No blocks, the old pick", got)
	}
}

// decideKnightOnly is blockTable.decide offering only the blocks the
// engine would: none on a flier.
func (b blockTable) decideKnightOnly(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	cards := append([]protocol.CardView{}, b.others...)
	for _, a := range b.attackers {
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
	}
	cards = append(cards, b.blockers...)
	me := newSeat(0, withLife(b.life))
	v := newView([]protocol.PlayerView{me, newSeat(1, b.opp...), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	var moves []legal.Move
	var names []string
	for _, a := range b.attackers {
		if hasFlying(a) {
			continue
		}
		for _, blk := range b.blockers {
			moves = append(moves, blockMove(t, 0, blk.InstanceID, a.InstanceID))
			names = append(names, "Block "+a.Name+" with "+blk.Name)
		}
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

func hasFlying(c protocol.CardView) bool {
	for _, k := range c.Abilities {
		if k == "flying" {
			return true
		}
	}
	return false
}
