package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_chump_now_test.go pins Config.BlockChumpNow (#6791) on a board cut
// down from judged-ff7f3bc2-1933-s3: a 10/10, a 6/6 and three 4/4s attack,
// more creatures wait at home, and the bot has one 2/1 card untapped and two
// creatures tapped.

type chumpNowBoard struct {
	life, oppLife int
	thirdSeat     bool
	home          []protocol.CardView
}

func (b chumpNowBoard) decide(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	skydiver := creature(cardID(1), 0, "Thieving Skydiver", 2, 1)
	cards := []protocol.CardView{
		skydiver,
		creature(cardID(2), 0, "Dragon Elemental", 4, 4, tapped()),
		creature(cardID(3), 0, "Stella Lee", 2, 4, tapped()),
	}
	var moves []legal.Move
	var names []string
	for i, pw := range []int{10, 6, 4, 4, 4} {
		a := creature(cardID(900+i), 1, []string{"The Ur-Dragon", "Jegantha", "Dragon", "Dragon", "Dragon"}[i], pw, pw, tapped())
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
		moves = append(moves, blockMove(t, 0, skydiver.InstanceID, a.InstanceID))
		names = append(names, "Block "+a.Name)
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	home := b.home
	if home == nil {
		home = []protocol.CardView{creature(cardID(950), 1, "Mulldrifter", 2, 2), creature(cardID(951), 1, "Burnished Hart", 2, 2)}
	}
	cards = append(cards, home...)
	third := newSeat(2, withEliminated())
	if b.thirdSeat {
		third = newSeat(2)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, withLife(b.oppLife)), third, newSeat(3, withEliminated())},
		withBattlefield(cards...), withTurn(10, 1, "declare_blockers"))
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// At 41 the combat leaves 13. With the Skydiver home stopping a 4/4, 12 of
// the next swing lands: 1 left. In front of The Ur-Dragon now it leaves 23,
// and 16 lands: 7 left.
func TestACardChumpsNowRatherThanNextTurn(t *testing.T) {
	b := chumpNowBoard{life: 41, oppLife: 30}
	if got := b.decide(t, nil); got != "Block The Ur-Dragon" {
		t.Fatalf("chose %q; want The Ur-Dragon chumped now", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockChumpNow = false }); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
}

func TestACardIsNotChumpedNowWhen(t *testing.T) {
	for name, b := range map[string]chumpNowBoard{
		"the next swing leaves enough life":       {life: 55, oppLife: 30},
		"the next swing may go at another seat":   {life: 41, oppLife: 30, thirdSeat: true},
		"it is needed for a kill on the way back": {life: 41, oppLife: 8, home: []protocol.CardView{}},
	} {
		if got := b.decide(t, nil); got != "No blocks" {
			t.Errorf("%s: chose %q; want No blocks", name, got)
		}
	}
}
