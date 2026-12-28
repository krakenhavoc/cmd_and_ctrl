package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_last_chance_test.go pins Config.TeamLastChance (#9575).

func noTeamLastChance(c *heuristic.Config) { c.TeamLastChance = false }

func atSeat(n int) cardOpt {
	return func(c *protocol.CardView) { c.AttackingTarget = seatID(n).String() }
}

// The bot has a 4/4 against a team on 10 with two 5/5 walls and 8 flying
// power split between its players, which kills the bot's team at 7 life. Its
// 4 power reaches 10 only with the teammate's 6/6.
func TestTheLastChanceSwingCountsTheTeam(t *testing.T) {
	for _, tc := range []struct {
		name   string
		life   int
		mate   protocol.CardView
		isBot  bool
		seats  func([]protocol.PlayerView)
		tweak  func(*heuristic.Config)
		fires  bool
		active int // the active seat, the bot or its teammate
	}{
		{"the teammate's declared attacker", 7, creature(cardID(2), 1, "Hakbal", 6, 6, tapped(), atSeat(3)), false, nil, nil, true, 0},
		{"switch off", 7, creature(cardID(2), 1, "Hakbal", 6, 6, tapped(), atSeat(3)), false, nil, noTeamLastChance, false, 0},
		{"a bot teammate's undeclared one", 7, creature(cardID(2), 1, "Hakbal", 6, 6), true, nil, nil, true, 0},
		{"a person's undeclared one", 7, creature(cardID(2), 1, "Hakbal", 6, 6), false, nil, nil, false, 0},
		{"a bot teammate that finished declaring", 7, creature(cardID(2), 1, "Hakbal", 6, 6), true, nil, nil, false, 1},
		{"a tapped teammate", 7, creature(cardID(2), 1, "Hakbal", 6, 6, tapped()), true, nil, nil, false, 0},
		{"a crack-back they live through", 20, creature(cardID(2), 1, "Hakbal", 6, 6, tapped(), atSeat(3)), false, nil, nil, false, 0},
		{"opponents who are no team", 7, creature(cardID(2), 1, "Hakbal", 6, 6, tapped(), atSeat(3)), false,
			func(s []protocol.PlayerView) { s[3].Team = 0 }, nil, false, 0},
	} {
		seats := teamSeats(tc.life, 10, func(s []protocol.PlayerView) { s[1].IsBot = tc.isBot })
		if tc.seats != nil {
			tc.seats(seats)
		}
		v := newView(seats, withTurn(36, tc.active, "declare_attackers"), withBattlefield(
			creature(cardID(1), 0, "Tracker", 4, 4), tc.mate,
			creature(cardID(900), 2, "Wall A", 5, 5), creature(cardID(901), 3, "Wall B", 5, 5),
			creature(cardID(902), 2, "Drakuseth", 5, 5, keywords("flying"), tapped()),
			creature(cardID(903), 3, "Goldspan", 3, 3, keywords("flying"), tapped()),
		))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 2), attackMove(t, 0, cardID(1), 3))
		d := decideWith(t, in, tc.tweak)
		if got := strings.Contains(d.Reason, "only out"); got != tc.fires {
			t.Errorf("%s: decided %q (%s), want the last-chance swing: %v", tc.name, chose(t, in, d), d.Reason, tc.fires)
		}
	}
}
