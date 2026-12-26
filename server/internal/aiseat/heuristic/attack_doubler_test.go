package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_doubler_test.go — #8370 (judged83 T3-14, seed 8383304 round 5):
// the bot's own Sawhorn Nemesis had chosen heuristic1, and its attacker's
// price there read the damage undoubled; while another seat was open the
// open-seat rule skipped the doubled seat unpriced.

// doublerAttackInput is seat 0's declare attackers step with a tapped
// Sawhorn Nemesis that chose seat 3 and an untapped 3/3, every seat at 40,
// and a 1/1 that can only chump for each seat in `chumps`.
func doublerAttackInput(t *testing.T, chumps ...int) aiseat.Input {
	t.Helper()
	nemesis := creature(cardID(1), 0, "Sawhorn Nemesis", 2, 4, tapped())
	nemesis.Purpose = &protocol.PurposeView{DoublesDamageToChosen: true}
	nemesis.ChosenPlayerID = seatID(3).String()
	bf := []protocol.CardView{nemesis, creature(cardID(2), 0, "Overclocked Electromancer", 3, 3)}
	for _, s := range chumps {
		bf = append(bf, creature(cardID(30+s), s, "Squire", 1, 1))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40)), newSeat(3, withLife(40))},
		withBattlefield(bf...), withTurn(5, 0, "declare_attackers"))
	return input(0, v, everySeatAttack(t, cardID(2))...)
}

func TestAttackReadsTheDoublerAtItsChosenSeat(t *testing.T) {
	off := func(c *heuristic.Config) { c.AttackReadsDamageDoublers = false }
	at3 := "Attack Seat3 with " + cardID(2)
	for name, in := range map[string]aiseat.Input{
		// Every seat chumps or takes it: the doubled seat takes six.
		"a chump at every seat": doublerAttackInput(t, 1, 2, 3),
		// Seats 1 and 2 open: the open-seat rule dropped seat 3, where
		// the hit is worth double.
		"seats 1 and 2 open": doublerAttackInput(t, 3),
	} {
		d0 := decideWith(t, in, off)
		d := decideWith(t, in, nil)
		t.Logf("%s: off %q (%s); on %q (%s)", name, chose(t, in, d0), d0.Reason, chose(t, in, d), d.Reason)
		if chose(t, in, d0) == at3 {
			t.Errorf("%s: back-out: with the switch off it attacked seat 3 too (%s)", name, d0.Reason)
		}
		if got := chose(t, in, d); got != at3 {
			t.Errorf("%s: attacked %q (%s); want seat 3, which the Nemesis doubles", name, got, d.Reason)
		}
	}
	// No doubler of the bot's at the table: nothing changes.
	in := doublerAttackInput(t, 3)
	in.View.Battlefield.Cards[0].Purpose = nil
	if a, b := decideWith(t, in, off), decideWith(t, in, nil); a.Index != b.Index {
		t.Errorf("with no doubler: off %q, on %q; want the same", chose(t, in, a), chose(t, in, b))
	}
}
