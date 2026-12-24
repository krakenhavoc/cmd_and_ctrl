package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_runaway_test.go pins #6985 (Config.PressRunawayLeader): on a
// 3-seat table, an attacker that survives the runaway leader's blockers
// goes at the leader, not at the trailing seat that cannot block it.

// runawayBoard is judged13 seed 27604 T5 cut down: my 6/6 Agitator Ant;
// seat 1 (mono-white-weenie, 40 life) with 11 power on board and one
// untapped 4/4; seat 2 (23 life) with a 3-power creature, tapped.
func runawayBoard(t *testing.T, leaderBlocker int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Agitator Ant", 6, 6),
		creature(cardID(900), 1, "Thalia's Lieutenant", leaderBlocker, 4),
		creature(cardID(901), 1, "Adeline, Resplendent Cathar", 4, 4, tapped()),
		creature(cardID(902), 1, "Elite Vanguard", 3, 1, tapped()),
		creature(cardID(910), 2, "Llanowar Elves", 3, 1, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(35)), newSeat(1, withLife(40)), newSeat(2, withLife(23))},
		withBattlefield(cards...), withTurn(5, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
	}
}

func TestAttackPressesARunawayLeader(t *testing.T) {
	v, moves := runawayBoard(t, 4)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); want the attack at the runaway leader", got, d.Reason)
	}
	// #7943's LeaderPastChumps would send it at the leader too.
	off := decideWith(t, in, func(c *heuristic.Config) { c.PressRunawayLeader, c.LeaderPastChumps = false, false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat2") {
		t.Fatalf("knob off: decided %q (%s); want the old attack at the open trailing seat", got, off.Reason)
	}
}

// A leader whose blocker kills the attacker is not pressed: the open
// seat is still the place to go.
func TestRunawayLeaderThatKillsTheAttackerIsNotPressed(t *testing.T) {
	v, moves := runawayBoard(t, 6)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); the leader's 6-power blocker kills the Ant", got, d.Reason)
	}
}
