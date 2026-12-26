package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_wide_punisher_test.go pins Config.WidePricesPunishers (#8502),
// cut down from bot187's seed 1871 round 9: the bot has eight small
// creatures, seat 1 is on 39 with Aurelia, the Law Above as an untapped
// 8/8 flying, vigilance, double strike.

func widePunisherBoard(t *testing.T, declared, life, power int) (protocol.GameView, []legal.Move) {
	t.Helper()
	a := aurelia(cardID(900), 1)
	a.Power, a.Toughness = 8, 8
	a.Abilities = append(a.Abilities, "double strike")
	cards := []protocol.CardView{a,
		creature(cardID(901), 2, "Bear", 2, 2, tapped()),
		creature(cardID(902), 3, "Bear", 2, 2, tapped())}
	moves := []legal.Move{passMove(0)}
	for i := 0; i < 8; i++ {
		id := cardID(1 + i)
		if i < declared {
			cards = append(cards, creature(id, 0, "Elf", power, power, attacking(1), tapped()))
			continue
		}
		cards = append(cards, creature(id, 0, "Elf", power, power))
		moves = append(moves, attackMove(t, 0, id, 1))
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(39)), newSeat(2, withLife(40)), newSeat(3, withLife(40))}
	return newView(seats, withBattlefield(cards...), withTurn(9, 0, "declare_attackers")), moves
}

// At 6 life the firings (a card at three attackers, 3 damage at five)
// cost more than the swing adds: it is not started, where the unpriced
// plan began one the gate would stop at its third member.
func TestAWideSwingAureliaStopsIsNotStarted(t *testing.T) {
	for _, life := range []int{3, 6} {
		v, moves := widePunisherBoard(t, 0, life, 2)
		in := input(0, v, moves...)
		if on := decideWith(t, in, nil); chose(t, in, on) != "Pass priority" {
			t.Errorf("at %d life: decided %q (%s); want no attack at Aurelia's seat", life, chose(t, in, on), on.Reason)
		}
		off := decideWith(t, in, func(c *heuristic.Config) { c.WidePricesPunishers = false })
		if !strings.Contains(off.Reason, "swing of") {
			t.Errorf("at %d life, switch off: decided %q (%s); want the unpriced swing, as before", life, chose(t, in, off), off.Reason)
		}
	}
}

// At 40 life the swing is worth the firings, and once two members are
// declared the third is sent: the gate does not stop a swing priced with
// what it sets off.
func TestAWideSwingPricedWithAureliaIsFinished(t *testing.T) {
	v, moves := widePunisherBoard(t, 2, 40, 2)
	in := input(0, v, moves...)
	if on := decideWith(t, in, nil); !strings.Contains(chose(t, in, on), "Seat1") || !strings.Contains(on.Reason, "swing of") {
		t.Errorf("decided %q (%s); want the swing finished at seat 1", chose(t, in, on), on.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.WidePricesPunishers = false })
	if chose(t, in, off) != "Pass priority" || !strings.Contains(off.Reason, "3rd attacker sets off") {
		t.Errorf("switch off: decided %q (%s); want the gate's stop, as before", chose(t, in, off), off.Reason)
	}
}
