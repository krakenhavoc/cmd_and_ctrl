package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// confirm_life_attack_test.go covers Config.ConfirmLifeReadsAttack
// (#9036): a confirm's life cost is charged at the life the next attack
// leaves.

// sylvanUnderAttack is sylvanBoard's draw step with three cards in hand
// and `attackers` 4/4s on the opponent's side.
func sylvanUnderAttack(t *testing.T, life, attackers int) (protocol.GameView, []legal.Move) {
	v, moves := sylvanBoard(t, life, 3)
	for i := range attackers {
		v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(300+i), 1, "Beast", 4, 4))
	}
	return v, moves
}

// attackRead is DefaultConfig with #9039's Config.PriceSylvanKeep off, so
// the Bear is taken at the life proxy and only the attack read moves the
// answer. What the Bear itself is worth is #9039's question, and
// sylvan_keep_test.go's TestSylvanKeepReadsTheAttackComing pins the two
// rules together.
func attackRead() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceSylvanKeep = false
	return c
}

// look10's seed 1010000, round 8: Sylvan Library's 4 life paid at 12 with
// a swing for 8 on the table, and the seat died at exactly 0.
func TestSylvanLibraryLifeReadsTheAttackComing(t *testing.T) {
	cases := []struct {
		name            string
		life, attackers int
		want            bool
	}{
		{"12 life, a board that reaches 8", 12, 2, false},
		{"12 life, nothing to attack", 12, 0, true},
		{"30 life, the same board", 30, 2, true},
	}
	for _, tc := range cases {
		v, moves := sylvanUnderAttack(t, tc.life, tc.attackers)
		in := input(0, v, moves...)
		got := chose(t, in, decide(t, heuristic.NewWithConfig(attackRead()), in))
		if (got == "Pay 4 life") != tc.want {
			t.Errorf("%s: chose %q, want pay=%v", tc.name, got, tc.want)
		}
	}
	// Off, the life was priced at 12 and paid.
	off := attackRead()
	off.ConfirmLifeReadsAttack = false
	v, moves := sylvanUnderAttack(t, 12, 2)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pay 4 life" {
		t.Errorf("switch off chose %q; the old price paid at 12", got)
	}
}

// An extra turn comes before any attack: the price is the bot's life now.
func TestSylvanLibraryLifeOnAnExtraTurnIsUnchanged(t *testing.T) {
	v, moves := sylvanUnderAttack(t, 12, 2)
	v.Turn.ExtraTurns = []int{0}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(attackRead()), in)); got != "Pay 4 life" {
		t.Errorf("with an extra turn next chose %q, want Pay 4 life", got)
	}
}
