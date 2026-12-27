package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_spare_test.go — #8700 (Config.CrackBackSpare): against two or
// more attackers that are each lethal, one blocker more than it takes
// stays home.

// TestTheSpareBlockerStaysHomeAgainstSeveralLethalAttackers is
// judged-1023ce24-1342-s0 cut down: the bot at 18 life, Kokusho free to
// attack an open seat, and summoning-sick chumps at home.
func TestTheSpareBlockerStaysHomeAgainstSeveralLethalAttackers(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.CrackBackSpare = false
	without := heuristic.NewWithConfig(cfg)
	for _, tc := range []struct {
		name   string
		powers []int
		chumps int
		home   bool
	}{
		{"three lethal attackers, three chumps and Kokusho", []int{27, 27, 21}, 3, true},
		{"two lethal attackers, two chumps and Kokusho", []int{27, 21}, 2, true},
		{"a spare stays without Kokusho", []int{27, 21}, 3, false},
		{"one lethal attacker", []int{27}, 1, false},
		{"two attackers that are lethal only together", []int{10, 10}, 2, false},
	} {
		cards := []protocol.CardView{creature(cardID(10), 0, "Kokusho, the Evening Star", 5, 5, keywords("flying"))}
		for i := range tc.chumps {
			c := creature(cardID(11+i), 0, "Mentor of the Meek", 2, 2)
			c.SummoningSick = true
			cards = append(cards, c)
		}
		for i, p := range tc.powers {
			cards = append(cards, creature(cardID(60+i), 2, "Grown creature", p, p))
		}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(18)), newSeat(1, withLife(33)), newSeat(2, withLife(36)), newSeat(3, withLife(28))},
			withBattlefield(cards...), withTurn(8, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 3))
		if d := decide(t, heuristic.New(), in); (d.Index == 0) != tc.home {
			t.Errorf("%s: chose %q (%s); want home %v", tc.name, in.Moves[d.Index].Label, d.Reason, tc.home)
		}
		if d := decide(t, without, in); d.Index == 0 {
			t.Errorf("%s: with CrackBackSpare off the bot stayed home: %s", tc.name, d.Reason)
		}
	}
}

// With exactly the blockers it needs, the bot had no spare to begin with,
// and the one that would leave still pays for the kill.
func TestTheLastNeededBlockerStillStaysHome(t *testing.T) {
	kokusho := creature(cardID(10), 0, "Kokusho, the Evening Star", 5, 5, keywords("flying"))
	chump := creature(cardID(11), 0, "Mentor of the Meek", 2, 2)
	chump.SummoningSick = true
	v := newView([]protocol.PlayerView{newSeat(0, withLife(18)), newSeat(1, withLife(33)), newSeat(2, withLife(36)), newSeat(3, withLife(28))},
		withBattlefield(kokusho, chump, creature(cardID(60), 2, "Grown creature", 27, 27), creature(cardID(61), 2, "Grown creature", 21, 21)),
		withTurn(8, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 3))
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s); want the needed blocker home", in.Moves[d.Index].Label, d.Reason)
	}
}
