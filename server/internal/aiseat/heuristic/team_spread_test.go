package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_spread_test.go pins Config.TeamSpread (#9588, attack_spread.go):
// at a Two-Headed Giant table the opponents share one life (CR 810.4,
// 810.9), so the life one of them was dealt this round is the team's,
// and Config.SpreadAttacks spreads nothing between them.

// teamSpreadBoard is seed 27100003's shape: the other team is on 18, and
// this round every point the bot's team dealt went at seat 2 (the wire
// counts it there, 12), none at seat 3. The bot's 3/3 may attack seat 2
// only; nothing of theirs is untapped.
func teamSpreadBoard(t *testing.T, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	bear := creature(cardID(1), 0, "Hill Giant", 3, 3)
	seats := teamSeats(30, 18, func(s []protocol.PlayerView) {
		s[1].IsBot = true
		s[2].LifeLostSinceTurnOf = map[string]int{s[0].ID: 12}
	})
	cards := append([]protocol.CardView{bear}, extra...)
	v := newView(seats, withBattlefield(cards...), withTurn(9, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, bear.InstanceID, 2))
}

func spreadPolicy(teamSpread bool) func(*heuristic.Config) {
	return func(c *heuristic.Config) { c.TeamSpread = teamSpread }
}

// The attack at seat 2 is priced as at seat 3 would be: no "hit this
// round" discount, the same value as with SpreadAttacks off.
func TestTeamSpreadDoesNotDiscountTheOpponentDealtTheTeamsLoss(t *testing.T) {
	in := teamSpreadBoard(t)
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "hit this round") {
		t.Errorf("decided %q (%s); want no spread discount at one team life", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttacks = false })
	if d.Reason != off.Reason {
		t.Errorf("reason %q, want %q as with SpreadAttacks off", d.Reason, off.Reason)
	}
	old := decideWith(t, in, spreadPolicy(false))
	if !strings.Contains(old.Reason, "hit this round") {
		t.Errorf("TeamSpread off decided %q (%s); the test no longer shows the discount", chose(t, in, old), old.Reason)
	}
}

// The same 3/3 against a tapped 4/4 that cracks back: the attack is
// worth sending only at its full price, so the discount kept it home.
func TestTeamSpreadSendsTheAttackTheDiscountKeptHome(t *testing.T) {
	brute := creature(cardID(5), 2, "Ogre Brute", 4, 4, tapped())
	in := teamSpreadBoard(t, brute)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Attack") {
		t.Errorf("decided %q (%s); want the 3/3 to swing at the team on 18", got, d.Reason)
	}
	old := decideWith(t, in, spreadPolicy(false))
	if got := chose(t, in, old); strings.HasPrefix(got, "Attack") {
		t.Errorf("TeamSpread off decided %q (%s); the test no longer shows the attack the discount kept home", got, old.Reason)
	}
}

// Off a team table nothing changes: three free-for-all opponents still
// spread (TestSpreadAttackGoesPastASeatHitHardThisRound), with the
// switch on or off.
func TestTeamSpreadLeavesFreeForAllAlone(t *testing.T) {
	v, moves := spreadBoard(t)
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, spreadPolicy(false)))
	if on != off || strings.Contains(on, "Seat2") {
		t.Fatalf("free-for-all: decided %q with TeamSpread and %q without; want the same, past seat 2", on, off)
	}
}
