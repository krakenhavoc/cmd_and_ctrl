package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_survivor_test.go is Config.BlockSurvivorOverChump
// (block_survivor.go, #7141) on judged-1e56464e-1816-s0's board: a 2/5
// facing a 9/9 and a 4/4.

func chumpFirst(c *heuristic.Config) { c.BlockSurvivorOverChump = false }

func TestASurvivingBlockComesBeforeAChump(t *testing.T) {
	board := func(life int, more ...protocol.CardView) blockTable {
		return blockTable{life: life, others: more,
			attackers: []protocol.CardView{creature(cardID(900), 1, "Bane of Progress", 9, 9), creature(cardID(901), 1, "Aberrant", 4, 4)},
			blockers:  []protocol.CardView{creature(cardID(1), 0, "Trostani", 2, 5)}}
	}
	const survive, chump = "Block Aberrant with Trostani", "Block Bane of Progress with Trostani"
	// 20 life: 11 after the block Trostani lives through.
	wantBlock(t, board(20), chumpFirst, survive, chump)
	// Another seat's 11 power: she stops the 8/8, and 3 gets past.
	two := []protocol.CardView{creature(cardID(30), 2, "Giant", 8, 8), creature(cardID(31), 2, "Giant", 3, 3)}
	wantBlock(t, board(20, two...), chumpFirst, survive, chump)
	// Two 12/12s kill after either block (12 past her at 11 life, 24 at
	// 16), so the life buys nothing and the creature is kept.
	both := []protocol.CardView{creature(cardID(30), 2, "Giant", 12, 12), creature(cardID(31), 2, "Giant", 12, 12)}
	wantBlock(t, board(20, both...), chumpFirst, survive, chump)
	// Unblocked, the swing kills: every point matters.
	wantBlock(t, board(13), chumpFirst, chump, chump)
}

// Another seat's four attackers (15 power) kill at 11 life with Trostani
// stopping one of them, and not at 16 with her gone: the chump is kept.
func TestAChumpWhoseLifeIsNeededIsKept(t *testing.T) {
	b := blockTable{life: 20,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Bane of Progress", 9, 9), creature(cardID(901), 1, "Aberrant", 4, 4)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Trostani", 2, 5)}}
	for i, pw := range []int{4, 4, 4, 3} {
		b.others = append(b.others, creature(cardID(30+i), 2, "Giant", pw, pw))
	}
	const chump = "Block Bane of Progress with Trostani"
	wantBlock(t, b, chumpFirst, chump, chump)
	// One less power and the survivor lives as well.
	b.others = b.others[:3]
	wantBlock(t, b, chumpFirst, "Block Aberrant with Trostani", chump)
}
