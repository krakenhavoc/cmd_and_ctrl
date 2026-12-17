package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// first_strike_team_test.go pins #6729's Config.FirstStrikeTeam
// (trample.go): a first-strike blocker holds a trampler in full only
// when the seat's first strikers can kill it together.

// TestFirstStrikersThatCannotKillHoldOnlyTheirToughness is B seed 7134,
// round 6. Seat 1 is on 12 with Aurelia (7/6 flier), Sram (2/2) and two
// 2-power first strikers. The bot's seven tramplers have 30 power; at
// most 11 is absorbed, so 19 gets through however seat 1 blocks. The old
// bound credited each first striker with a whole trampler and read 9.
func TestFirstStrikersThatCannotKillHoldOnlyTheirToughness(t *testing.T) {
	tr := keywords("trample")
	fs := keywords("first strike")
	cards := []protocol.CardView{
		creature(cardID(10), 0, "Avenger", 7, 7, tr),
		creature(cardID(11), 0, "Goreclaw", 6, 5, tr),
		creature(cardID(12), 0, "Dragon", 6, 6, keywords("flying", "trample")),
		creature(cardID(13), 0, "Ooze", 5, 5, tr),
		creature(cardID(14), 0, "Plant", 2, 3, tr),
		creature(cardID(15), 0, "Plant", 2, 3, tr),
		creature(cardID(16), 0, "Plant", 2, 3, tr),
		creature(cardID(20), 1, "Aurelia", 7, 6, keywords("flying")),
		creature(cardID(21), 1, "Sram", 2, 2),
		creature(cardID(22), 1, "Danitha", 2, 2, fs),
		creature(cardID(23), 1, "Thalia", 2, 1, fs),
	}
	moves := []legal.Move{passMove(0)}
	for i := 10; i <= 16; i++ {
		moves = append(moves, attackMove(t, 0, cardID(i), 1))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(34)), newSeat(1, withLife(12)), newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(cards...),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, moves...)
	policy := func(on bool) *heuristic.Policy {
		cfg := heuristic.DefaultConfig()
		cfg.FirstStrikeTeam = on
		return heuristic.NewWithConfig(cfg)
	}
	if off := decide(t, policy(false), in); strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: %q (%s); want the old reading, no kill", chose(t, in, off), off.Reason)
	}
	if on := decide(t, policy(true), in); !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: %q (%s); want the all-in, 19 through", chose(t, in, on), on.Reason)
	}
}

// TestFirstStrikersThatKillTogetherStillHold: two 3-power first strikers
// kill a 6/6 trampler together before it deals damage, so the bound
// still credits them with all of it, and 6 power into a seat on 3 is no
// kill.
func TestFirstStrikersThatKillTogetherStillHold(t *testing.T) {
	fs := keywords("first strike")
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(34)), newSeat(1, withLife(3)), newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(
			creature(cardID(10), 0, "Wurm", 6, 6, keywords("trample")),
			creature(cardID(20), 1, "Knight", 3, 1, fs),
			creature(cardID(21), 1, "Knight", 3, 1, fs),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1))
	cfg := heuristic.DefaultConfig()
	if on := decide(t, heuristic.NewWithConfig(cfg), in); strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("chose %q (%s); the two first strikers kill the Wurm first, so it is no kill", chose(t, in, on), on.Reason)
	}
}
