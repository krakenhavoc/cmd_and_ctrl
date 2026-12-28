package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The guard of atPunisherBest alone (#9577): the punisher pings the drawer
// for 1, which the draw-punisher clock does not count. A team on 2 life
// loses both to its two draws, so the answer stays at the punisher. One
// player on 2 life loses 1, and the answer goes at the 8/8.
func TestTheUpkeepAnswerCountsTheTeammatesDraw(t *testing.T) {
	off := func(c *heuristic.Config) { c.DrawPunishersCountTheStep = false }
	for _, tc := range []struct {
		name  string
		teams bool
		life  int
		tweak func(*heuristic.Config)
		stays bool
	}{
		{"a team on 2", true, 2, nil, true},
		{"switch off", true, 2, off, false},
		{"a team on 26", true, 26, nil, false},
		{"one player on 2", false, 2, nil, false},
	} {
		in, punisher, dragon := punisherUpkeep(t, tc.life, true)
		in.View.Seats = append(in.View.Seats, newSeat(2, withLife(tc.life)), newSeat(3))
		if tc.teams {
			for i := range in.View.Seats {
				in.View.Seats[i].Team = 1 + i%2
			}
		}
		for i := range in.View.Battlefield.Cards {
			if c := &in.View.Battlefield.Cards[i]; len(c.AbilityRows) > 0 {
				c.AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "opponent_draw", Targets: &[]protocol.TargetPurposeView{{Damage: 1}}}
			}
		}
		want := dragon
		if tc.stays {
			want = punisher
		}
		d := decideWith(t, in, tc.tweak)
		if got := chose(t, in, d); got != want {
			t.Errorf("%s: chose %q (%s), want %q", tc.name, got, d.Reason, want)
		}
	}
}
