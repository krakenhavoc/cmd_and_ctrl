package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_leader_chumps_test.go pins #7943 (Config.LeaderPastChumps).

// leaderChumpBoard is bot70 seed 7070409 T6 cut down: my 5/5 and a
// tapped 3/4; seat 1 (36 life) with no creatures; seat 2, the table
// leader (32 life), with a tapped 5/5 and one untapped blocker; seat 3
// (20 life) with three 1/1 Humans and a tapped 4/1, so the leader is
// not a runaway one (#6985).
func leaderChumpBoard(t *testing.T, blockerPower int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Hedge Shredder", 5, 5),
		creature(cardID(2), 0, "Meren of Clan Nel Toth", 3, 4, tapped()),
		creature(cardID(900), 2, "Stonecoil Serpent", 5, 5, tapped()),
		creature(cardID(901), 2, "Grumgully, the Generous", blockerPower, 3),
		creature(cardID(902), 2, "Kalonian Hydra", 6, 6, tapped()),
		creature(cardID(910), 3, "Human", 1, 1, isToken()),
		creature(cardID(911), 3, "Human", 1, 1, isToken()),
		creature(cardID(912), 3, "Human", 1, 1, isToken()),
		creature(cardID(913), 3, "Thalia, Guardian of Thraben", 4, 1, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(34)), newSeat(1, withLife(36)), newSeat(2, withLife(32)), newSeat(3, withLife(20))},
		withBattlefield(cards...), withTurn(6, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	}
}

func TestAttackGoesAtTheLeaderPastItsChumpBlocker(t *testing.T) {
	v, moves := leaderChumpBoard(t, 3)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") || !strings.Contains(d.Reason, "(table leader)") {
		t.Fatalf("decided %q (%s); want the attack at the table leader, whose 3/3 can only chump", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.LeaderPastChumps = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") {
		t.Fatalf("switch off: decided %q (%s); want the old attack at the open seat", got, off.Reason)
	}
}

// A leader whose blocker kills the attacker keeps the open-seat rule.
func TestLeaderWhoseBlockerKillsTheAttackerKeepsTheOpenSeat(t *testing.T) {
	v, moves := leaderChumpBoard(t, 5)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); the leader's 5-power blocker kills the 5/5", got, d.Reason)
	}
}

func isToken() cardOpt { return func(c *protocol.CardView) { c.IsToken = true } }
