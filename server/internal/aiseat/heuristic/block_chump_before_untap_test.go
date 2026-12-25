package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_chump_before_untap_test.go pins Config.BlockChumpBeforeUntap
// (#8175) on bot109's seed 10900502, round 8: the bot (seat 0) is on 34
// with Angelic Aberration (4/4) its only untapped creature, seat 2's 14/14
// and 10/10 attack it, and seat 3, whose turn comes before the bot's, has
// a 5/5, a 5/6 and a 7/8 at home.

type beforeUntapBoard struct {
	life      int
	nextSeat  []int // seat 3's creatures' power
	commander bool
}

func (b beforeUntapBoard) decide(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	aberration := creature(cardID(1), 0, "Angelic Aberration", 4, 4, withAbilities("flying", "vigilance"))
	aberration.IsCommander = b.commander
	cards := []protocol.CardView{aberration, creature(cardID(2), 0, "Kozilek's Unsealing", 3, 3, tapped())}
	var moves []legal.Move
	var names []string
	for i, pw := range []int{14, 10} {
		a := creature(cardID(900+i), 2, []string{"Ulvenwald Hydra", "Apex Devastator"}[i], pw, pw, tapped())
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
		moves = append(moves, blockMove(t, 0, aberration.InstanceID, a.InstanceID))
		names = append(names, "Block "+a.Name)
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	next := b.nextSeat
	if next == nil {
		next = []int{5, 5, 7}
	}
	for i, pw := range next {
		cards = append(cards, creature(cardID(950+i), 3, "Seat 3 creature", pw, pw+1))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, withEliminated()), newSeat(2, withLife(16)), newSeat(3, withLife(40))},
		withBattlefield(cards...), withTurn(30, 2, "declare_blockers"))
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// At 34 the combat leaves 10, and seat 3's 17 less the 7/8 the Aberration
// stops is the rest of it. Chumping the Hydra leaves 24, and 7 after seat 3.
func TestACardChumpsBeforeTheSeatsThatSwingBeforeItUntaps(t *testing.T) {
	b := beforeUntapBoard{life: 34}
	if got := b.decide(t, nil); got != "Block Ulvenwald Hydra" {
		t.Fatalf("chose %q; want the Hydra chumped now", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockChumpBeforeUntap = false }); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
}

func TestACardIsNotChumpedBeforeUntapWhen(t *testing.T) {
	for name, b := range map[string]beforeUntapBoard{
		"the combat leaves enough life":      {life: 60},
		"the next seat's swing is small":     {life: 34, nextSeat: []int{2, 2}},
		"the next seat has nothing to swing": {life: 34, nextSeat: []int{}},
		"the blocker is the bot's commander": {life: 34, commander: true},
	} {
		if got := b.decide(t, nil); got != "No blocks" {
			t.Errorf("%s: chose %q; want No blocks", name, got)
		}
	}
}
