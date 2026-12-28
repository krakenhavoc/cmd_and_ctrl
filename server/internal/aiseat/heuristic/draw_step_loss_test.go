package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func drawStepOff(c *Config) { c.DrawPunishersCountTheStep = false }

// visionsWindow decides the window of seed 9520061, turn 7, at life, as the
// policy that had seen the bot's last two turns: its library went from 84 to
// 83 to the window's 81.
func visionsWindow(t *testing.T, life int, tweak func(*Config)) string {
	t.Helper()
	in := loadTestdataInput(t, "testdata/9577-spiteful-visions-at-four.json.gz")
	in.View.Seats[0].Life, in.View.Seats[1].Life = life, life
	cfg := DefaultConfig()
	if tweak != nil {
		tweak(&cfg)
	}
	p := NewWithConfig(cfg)
	p.libGame = in.View.ID + "/" + in.Seat.String()
	p.libMarks = []libraryMark{{turn: 5, count: 84}, {turn: 6, count: 83}}
	d, err := p.Decide(context.Background(), in)
	if err != nil || d.Index < 0 {
		t.Fatal(d, err)
	}
	t.Log(in.Moves[d.Index].Label, "|", d.Reason)
	return strings.TrimPrefix(in.Moves[d.Index].Label, "Cast Beast Within targeting ")
}

// A Two-Headed Giant team on 4 life draws two cards a player under an
// opponent's Spiteful Visions, 1 damage each. The answer goes at the
// Visions; read by one card it was moved to a 6/6, as in the game.
func TestTheAnswerStaysAtADrawPunisherThatKillsTheTeam(t *testing.T) {
	const visions, demon = "Spiteful Visions", "Demon of Fate's Design"
	if got := visionsWindow(t, 4, drawStepOff); got != demon {
		t.Errorf("switch off chose %q, want the game's %q", got, demon)
	}
	if got := visionsWindow(t, 4, nil); got != visions {
		t.Errorf("chose %q, want %q", got, visions)
	}
	// At 20 life four damage is no reason to spare the 6/6, now or in the
	// main phase.
	on, off := visionsWindow(t, 20, nil), visionsWindow(t, 20, drawStepOff)
	if on == visions || on != off {
		t.Errorf("at 20 life chose %q with the switch on and %q off", on, off)
	}
}

// visionsRows is Spiteful Visions' two rows.
func visionsRows() []protocol.AbilityRowView {
	return []protocol.AbilityRowView{
		{Kind: "triggered", Purpose: &protocol.PurposeView{DrawStepDraws: 1}},
		{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1, DrawerAnyPlayer: true}},
	}
}

func TestDrawStepCounts(t *testing.T) {
	crawler := []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1}}}
	for _, tc := range []struct {
		name       string
		teams      bool
		life       int
		controller int
		rows       []protocol.AbilityRowView
		limit      int // the bot's draw limit, 0 for none
		tapped     bool
		draws      int
		clock      int // drawPunisherClock with the switch on
		was        int // and off
	}{
		{"both teammates draw two", true, 4, 2, visionsRows(), 0, false, 4, 1, 0},
		{"and one each under a Crawler", true, 4, 2, crawler, 0, false, 2, 2, 0},
		{"no team: the bot's two alone", false, 4, 2, visionsRows(), 0, false, 2, 2, 0},
		{"no team and one card a step", false, 3, 2, crawler, 0, false, 1, 3, 3},
		{"a draw limit", false, 3, 2, visionsRows(), 1, false, 1, 3, 3},
		{"no extra card while it is tapped", false, 3, 2, visionsRows(), 0, true, 1, 3, 3},
		{"the teammate's Crawler spares the team", true, 3, 1, crawler, 0, false, 2, 0, 3},
		{"the teammate's Visions does not", true, 4, 1, visionsRows(), 0, false, 4, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := teamTurnInput(0, 0, "upkeep", nil)
			for i := range in.View.Seats {
				in.View.Seats[i].Life = tc.life
				if !tc.teams {
					in.View.Seats[i].Team = 0
				}
			}
			if tc.limit > 0 {
				in.View.Seats[0].DrawLimit = &protocol.DrawLimitView{Max: tc.limit, Left: tc.limit}
			}
			id := in.View.Seats[tc.controller].ID
			in.View.Battlefield.Cards = []protocol.CardView{{InstanceID: "p", Name: "Punisher", TypeLine: "Enchantment",
				Controller: id, Owner: id, Tapped: tc.tapped, AbilityRows: tc.rows}}
			on, off := DefaultConfig(), DefaultConfig()
			drawStepOff(&off)
			st := NewWithConfig(on).newState(in)
			if n := st.stepDraws(on); n != tc.draws {
				t.Errorf("the step's draws: %d, want %d", n, tc.draws)
			}
			if n := st.stepDraws(off); n != 1 {
				t.Errorf("switch off: %d draws, want 1", n)
			}
			c := st.bf["p"]
			if n, was := st.drawPunisherClock(on, c), st.drawPunisherClock(off, c); n != tc.clock || was != tc.was {
				t.Errorf("turns to the kill: %d on and %d off, want %d and %d", n, was, tc.clock, tc.was)
			}
		})
	}
}
