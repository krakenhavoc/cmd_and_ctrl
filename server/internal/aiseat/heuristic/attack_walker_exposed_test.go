package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_exposed_test.go pins Config.WalkerOutnumberLoss
// (attack_walker_exposed.go, #10004) on bot313's seed 31310403, round 5:
// Thrashing Brontodon is already attacking Vraska, Betrayal's Sting on 2
// loyalty, and Deeproot Elite (1/1) is offered the same walker past
// seat 1's one untapped creature, Professional Face-Breaker (2/3).

func noWalkerOutnumber(c *heuristic.Config) { c.WalkerOutnumberLoss = false }

func vraskaBoard(t *testing.T, blocker protocol.CardView) aiseat.Input {
	t.Helper()
	bronto := creature(cardID(2), 0, "Thrashing Brontodon", 3, 4)
	bronto.Tapped = true
	bronto.AttackingTarget = cardID(900)
	elite := creature(cardID(1), 0, "Deeproot Elite", 1, 1)
	elite.ManaCost = "{1}{G}"
	vraska := walkerCard(cardID(900), 1, "Vraska, Betrayal's Sting", 2)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	v := newView(seats, withBattlefield(elite, bronto, vraska, blocker), withTurn(20, 0, "declare_attackers"))
	return input(0, v, passMove(0), walkerAttackMove(t, 0, cardID(1), cardID(900), "Vraska, Betrayal's Sting"))
}

func walkerChose(t *testing.T, in aiseat.Input, mut func(*heuristic.Config)) (bool, string) {
	t.Helper()
	d := decideWith(t, in, mut)
	got := chose(t, in, d)
	return strings.Contains(got, "Vraska"), got + " (" + d.Reason + ")"
}

func TestWalkerAttackPastAFreeKillIsNotUndefended(t *testing.T) {
	face := creature(cardID(901), 1, "Professional Face-Breaker", 2, 3)
	face.Abilities = []string{"menace"}
	in := vraskaBoard(t, face)
	if ok, got := walkerChose(t, in, nil); ok {
		t.Errorf("Elite at Vraska past Face-Breaker: %s; want no attack, the block kills it free", got)
	}
	if ok, got := walkerChose(t, in, noWalkerOutnumber); !ok {
		t.Errorf("switch off: %s; want the old 'undefended' attack that was the miss", got)
	}
	if heuristic.BaselineConfig().WalkerOutnumberLoss {
		t.Error("BaselineConfig must read the walker's blockers as drawn")
	}
}

// A blocker that only trades with the Elite (a 1/1) is no free kill: the
// earlier attacker still draws it, and the attack is made as before.
func TestWalkerAttackPastATradeIsStillUndefended(t *testing.T) {
	in := vraskaBoard(t, creature(cardID(901), 1, "Squire", 1, 1))
	on, gotOn := walkerChose(t, in, nil)
	off, gotOff := walkerChose(t, in, noWalkerOutnumber)
	if on != off {
		t.Errorf("a trading blocker: on %s, off %s; want the same choice", gotOn, gotOff)
	}
}
