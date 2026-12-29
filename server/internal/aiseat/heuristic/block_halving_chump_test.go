package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_halving_chump_test.go — Config.BlockChumpsHalvers (#10137):
// judged138's three windows, a Shredder, Shadow Master copy at a seat
// with high life and a blocker it could spare.

// shredderCopy is a Shredder token copy as the wire carries it: a hit
// that halves the player's life.
func shredderCopy(size int) protocol.CardView {
	c := creature(cardID(900), 1, "Shredder, Shadow Master", size, size)
	c.IsToken = true
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "that player loses half their life, rounded up",
		Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", HalvesLife: true}}}
	return c
}

func chumpsHalvers(on bool) func(*heuristic.Config) {
	return func(c *heuristic.Config) { c.BlockChumpsHalvers = on }
}

// Seed 13810402, round 5: the bot on 28 with Cruel Celebrant, Shredder
// 5/5 and Yuriko 1/3 at it. It went to 9 and was eliminated next round.
// Seed 13810401, round 5: on 37 with Thopter Engineer against a 6/6 copy.
func TestBlockChumpsAHalvingCopyAtHighLife(t *testing.T) {
	yuriko := creature(cardID(901), 1, "Yuriko, the Tiger's Shadow", 1, 3, commander())
	for _, c := range []struct {
		name  string
		table blockTable
		want  string
	}{
		{"13810402 R5", blockTable{life: 28, attackers: []protocol.CardView{shredderCopy(5), yuriko},
			blockers: []protocol.CardView{creature(cardID(1), 0, "Cruel Celebrant", 1, 2)}, opp: []seatOpt{withHandCount(3)}},
			"Block Shredder, Shadow Master with Cruel Celebrant"},
		{"13810401 R5", blockTable{life: 37, attackers: []protocol.CardView{shredderCopy(6)},
			blockers: []protocol.CardView{creature(cardID(1), 0, "Thopter Engineer", 1, 3)}, opp: []seatOpt{withHandCount(3)}},
			"Block Shredder, Shadow Master with Thopter Engineer"},
	} {
		if got := c.table.decide(t, chumpsHalvers(true)); got != c.want {
			t.Errorf("%s: chose %q; want %q", c.name, got, c.want)
		}
		// The owner chose this rule on #10137: DefaultConfig ships it.
		if got := c.table.decide(t, nil); got != c.want {
			t.Errorf("%s, DefaultConfig: chose %q; want %q", c.name, got, c.want)
		}
		if got := c.table.decide(t, chumpsHalvers(false)); got == c.want {
			t.Errorf("%s, switch off: chose %q; want today's price, which keeps the blocker", c.name, got)
		}
	}
}

// The commander is not spent this way (seed 13810401's Goreclaw), and a
// copy whose hit the block saves too little of the bot's life from is
// priced as before.
func TestBlockHalvingChumpSparesTheCommander(t *testing.T) {
	goreclaw := blockTable{life: 46, attackers: []protocol.CardView{shredderCopy(6)},
		blockers: []protocol.CardView{creature(cardID(1), 0, "Goreclaw, Terror of Qal Sisma", 4, 3, commander())}, opp: []seatOpt{withHandCount(3)}}
	if on, off := goreclaw.decide(t, chumpsHalvers(true)), goreclaw.decide(t, chumpsHalvers(false)); on != off {
		t.Errorf("Goreclaw: %q with the switch, %q without; want the same", on, off)
	}
	small := blockTable{life: 28, attackers: []protocol.CardView{shredderCopy(5)},
		blockers: []protocol.CardView{creature(cardID(1), 0, "Cruel Celebrant", 1, 2)}, opp: []seatOpt{withHandCount(3)}}
	tweak := func(c *heuristic.Config) { c.BlockChumpsHalvers, c.BlockHalverChumpShare = true, 0.9 }
	if on, off := small.decide(t, tweak), small.decide(t, chumpsHalvers(false)); on != off {
		t.Errorf("share 0.9: %q with the switch, %q without; want the same", on, off)
	}
}
