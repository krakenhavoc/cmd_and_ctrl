package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_doubler_test.go is #8217's Config.CountsDamageDoublers: a
// Sawhorn Nemesis that chose the bot doubles the combat damage it reads
// coming at it.

// nemesisTable is seed 11500207 round 10's attack (seq 1903) at the
// declare blockers step: an opponent's Sawhorn Nemesis (2/4) and Hideous
// Taskmaster (7/2) attack the bot at `life`, unblocked, with Take the
// Bait in hand and mana for it. The Nemesis chose `chosen`.
func nemesisTable(t *testing.T, life int, chosen string) aiseat.Input {
	t.Helper()
	nemesis := creature(cardID(1), 1, "Sawhorn Nemesis", 2, 4, attacking(0))
	nemesis.Purpose = &protocol.PurposeView{DoublesDamageToChosen: true}
	nemesis.ChosenPlayerID = chosen
	taskmaster := creature(cardID(2), 1, "Hideous Taskmaster", 7, 2, attacking(0))
	bf := append([]protocol.CardView{nemesis, taskmaster, creature(cardID(3), 0, "Agitator Ant", 4, 4)}, manaLands(4, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(takeTheBait(cardID(20)))), newSeat(1, withLife(36))},
		withBattlefield(bf...), withTurn(12, 1, "declare_blockers"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), castBait))
}

func TestADamageDoublerOnTheBotIsReadInCombat(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.CountsDamageDoublers = false })
	me, other := seatID(0).String(), seatID(1).String()
	for _, tc := range []struct {
		name    string
		life    int
		chosen  string
		on, off string
	}{
		// 9 read undoubled is under half of 35; 18 is over it (#6770).
		{"seq 1903: the Nemesis chose the bot at 35", 35, me, castBait, pass},
		{"the Nemesis chose another player", 35, other, pass, pass},
		// 18 at 40 is under half either way.
		{"doubled, still under half its life", 40, me, pass, pass},
		// 9 doubled kills at 17: lethal, where 9 is not half of 17.
		{"doubled, lethal at 17", 17, me, castBait, castBait},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := nemesisTable(t, tc.life, tc.chosen)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != tc.on {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.on)
			}
			if got := chose(t, in, decide(t, off, in)); got != tc.off {
				t.Errorf("switch off: chose %q, want %q", got, tc.off)
			}
		})
	}
}
