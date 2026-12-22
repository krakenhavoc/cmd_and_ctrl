package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_block_test.go pins Config.BlockForCrown (#7226): a block that
// keeps the monarch or the initiative is worth the crown, unless some
// attacker gets through whatever the bot blocks (CR 725.2, CR 726.3a).

// decideCrown is blockTable.decide with the bot's seat holding the
// crowns set.
func (b blockTable) decideCrown(t *testing.T, crown func(v *protocol.GameView), tweak func(*heuristic.Config)) string {
	t.Helper()
	cards := append([]protocol.CardView{}, b.others...)
	for _, a := range b.attackers {
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
	}
	cards = append(cards, b.blockers...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, b.opp...), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(6, 1, "declare_blockers"))
	if crown != nil {
		crown(&v)
	}
	var moves []legal.Move
	var names []string
	for _, a := range b.attackers {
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

func crownUnguarded(c *heuristic.Config) { c.BlockForCrown = false }

// TestCrownBlockChumpsForTheMonarch is seed 310014 turn 6 with a token
// to spare: the bot, the monarch on 36, faces one 4/4 Elemental token
// and holds a 1/1 Squirrel token. At 36 the chump saves nothing worth a
// creature; the crown is worth it. The initiative is the same. (The
// window itself offered a 4/4 card for the token, which the trade cost
// still prices below the crown, and stays a pass.)
func TestCrownBlockChumpsForTheMonarch(t *testing.T) {
	elemental := creature(cardID(900), 1, "Elemental", 4, 4)
	elemental.IsToken = true
	squirrel := creature(cardID(1), 0, "Squirrel", 1, 1)
	squirrel.IsToken = true
	b := blockTable{
		life:      36,
		attackers: []protocol.CardView{elemental},
		blockers:  []protocol.CardView{squirrel},
	}
	const want = "Block Elemental with Squirrel"
	if got := b.decideCrown(t, monarchAt(0), crownUnguarded); got == want {
		t.Fatalf("switch off already chose %q; the board does not test the switch", got)
	}
	for name, crown := range map[string]func(*protocol.GameView){"monarch": monarchAt(0), "initiative": initiativeAt(0)} {
		if got := b.decideCrown(t, crown, nil); got != want {
			t.Errorf("%s: chose %q; want %q", name, got, want)
		}
	}
	// Not the bot's crown: no credit.
	if got := b.decideCrown(t, monarchAt(2), nil); got == want {
		t.Errorf("monarch elsewhere: chose %q; want the switch-off pick", got)
	}
}

// TestCrownBlockLostAnyway is seed 310013 turn 8: two attackers and one
// blocker, so a hit lands whatever the bot does and the crown earns no
// block.
func TestCrownBlockLostAnyway(t *testing.T) {
	b := blockTable{
		life: 21,
		attackers: []protocol.CardView{
			creature(cardID(900), 1, "Dire Fleet Daredevil", 2, 1),
			creature(cardID(901), 1, "Yuma, Proud Protector", 6, 6),
		},
		blockers: []protocol.CardView{creature(cardID(1), 0, "Slither Blade", 1, 2)},
	}
	on, off := b.decideCrown(t, monarchAt(0), nil), b.decideCrown(t, monarchAt(0), crownUnguarded)
	if on != off {
		t.Fatalf("chose %q with the switch and %q without; want the same", on, off)
	}
}

// TestCrownBlockTrampleGetsThrough: a 1/1 chump in front of a 6/6
// trampler still lets damage through, so the crown buys no chump.
func TestCrownBlockTrampleGetsThrough(t *testing.T) {
	wurm := creature(cardID(900), 1, "Wurm", 6, 6, keywords("trample"))
	b := blockTable{
		life:      30,
		attackers: []protocol.CardView{wurm},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Squirrel", 1, 1)},
	}
	if on, off := b.decideCrown(t, monarchAt(0), nil), b.decideCrown(t, monarchAt(0), crownUnguarded); on != off {
		t.Fatalf("chose %q with the switch and %q without; want the same", on, off)
	}
}

// TestCrownBlockTwoBlockersTwoAttackers: each attacker has a blocker of
// its own, so the first block is credited the crown.
func TestCrownBlockTwoBlockersTwoAttackers(t *testing.T) {
	b := blockTable{
		life: 36,
		attackers: []protocol.CardView{
			creature(cardID(900), 1, "Elemental", 4, 4),
			creature(cardID(901), 1, "Bear", 2, 2),
		},
		blockers: []protocol.CardView{
			creature(cardID(1), 0, "Crown-Hunter Hireling", 4, 4),
			creature(cardID(2), 0, "Wall", 0, 4),
		},
	}
	if got := b.decideCrown(t, monarchAt(0), nil); got == "No blocks" {
		t.Fatalf("chose %q; want a block that starts keeping the crown", got)
	}
}
