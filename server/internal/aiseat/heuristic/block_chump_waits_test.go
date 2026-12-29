package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_chump_waits_test.go pins #10052 (Config.BlockChumpWaitsForSwing,
// other direction, block_chump_waits.go): the bot (seat 0) is attacked by
// seat 1's 3/3, its only creature is a 1/1 Spirit token, and seat 2, whose
// turn comes before the bot untaps, has an untapped 9/9. Chumping the 3/3 at
// 6 leaves the bot dead to the 9/9; taking the 3 keeps the Spirit for it.

type waitBoard struct {
	life     int
	blocker  [2]int // the bot's creature's power and toughness
	token    bool
	nextSeat []int // seat 2's creatures' power
	atk      int   // seat 1's attacker's power and toughness
	flier    bool  // seat 2's creatures fly
	trampler bool
}

func (b waitBoard) decide(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	pw, tg := b.blocker[0], b.blocker[1]
	if pw == 0 && tg == 0 {
		pw, tg = 1, 1
	}
	me := creature(cardID(1), 0, "Spirit", pw, tg)
	me.IsToken = b.token
	if b.token {
		me.TypeLine = "Token Creature — Spirit"
	}
	cards := []protocol.CardView{me}
	atkPow := b.atk
	if atkPow == 0 {
		atkPow = 3
	}
	var opts []cardOpt
	opts = append(opts, tapped())
	if b.trampler {
		opts = append(opts, withAbilities("trample"))
	}
	a := creature(cardID(900), 1, "Grizzled Outrider", atkPow, atkPow, opts...)
	a.AttackingTarget = seatID(0).String()
	cards = append(cards, a)
	moves := []legal.Move{blockMove(t, 0, me.InstanceID, a.InstanceID), finishBlocksMove(0)}
	names := []string{"Block", "No blocks"}
	next := b.nextSeat
	if next == nil {
		next = []int{9}
	}
	for i, p := range next {
		c := creature(cardID(950+i), 2, "Seat 2 creature", p, p)
		if b.flier {
			c = creature(cardID(950+i), 2, "Seat 2 creature", p, p, withAbilities("flying"))
		}
		cards = append(cards, c)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(cards...), withTurn(30, 1, "declare_blockers"))
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// The issue's board: at 6 the chump leaves the bot dead to the 9/9, and
// taking the 3 leaves 3 with the Spirit home for it.
func TestAChumpWaitsForTheSwingBeforeUntap(t *testing.T) {
	for name, b := range map[string]waitBoard{
		"a Spirit token at 6":  {life: 6, token: true},
		"a Spirit token at 4":  {life: 4, token: true},
		"a 2/2 creature at 6":  {life: 6, blocker: [2]int{2, 2}},
		"a 9/9 and a 2/2 at 7": {life: 7, token: true, nextSeat: []int{9, 2}},
		"a 2/2 creature at 5":  {life: 5, blocker: [2]int{2, 2}},
	} {
		if got := b.decide(t, nil); got != "No blocks" {
			t.Errorf("%s: chose %q; want No blocks, the creature kept for the 9/9", name, got)
		}
	}
	b := waitBoard{life: 6, token: true}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockChumpWaitsForSwing = false }); got != "Block" {
		t.Fatalf("switch off: chose %q; want the old chump", got)
	}
}

func TestAChumpIsStillMadeWhen(t *testing.T) {
	for name, b := range map[string]waitBoard{
		// 3 through at 3 is death now: the chump is needed to survive.
		"the bot needs it to survive this combat": {life: 3, token: true},
		// Seat 2's 9/9 and 9/9: kept home the Spirit stops one, and the
		// other kills the bot either way.
		"the next seat kills the bot either way": {life: 6, token: true, nextSeat: []int{9, 9}},
		// A ground Spirit kept home stops no 9/9 flier.
		"the next seat's 9/9 flies": {life: 6, token: true, flier: true},
	} {
		if got := b.decide(t, nil); got != "Block" {
			t.Errorf("%s: chose %q; want the chump", name, got)
		}
	}
}
