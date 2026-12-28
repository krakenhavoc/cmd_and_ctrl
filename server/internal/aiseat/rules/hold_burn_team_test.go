package rules_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/rules"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teamBurnWindow is burnWindow(4) at a Two-Headed Giant table with the bot
// in its team's second seat, on `active`'s turn. Its teammate is seat 0,
// and an opponent has a creature the burn kills.
func teamBurnWindow(active int, step string) protocol.GameView {
	v := burnWindow(4)
	v.Seats[0], v.Seats[1] = v.Seats[1], v.Seats[0]
	for i := range v.Seats {
		v.Seats[i].Seat, v.Seats[i].Team = i, i/2+1
	}
	next := (active + 2) % 4
	v.Turn.ActiveSeat, v.Turn.ActiveTeam, v.Turn.NextSeat, v.Turn.Step = active, active/2+1, &next, step
	v.Battlefield.Cards[1] = burnCreature(1, 2, 3, 3)
	return v
}

// A team's turn is each teammate's own (CR 805.4a, ADR 0248 §7), and
// active_seat and next_seat name only its first player. A bot in the
// second seat must be asked in the end step before its team's turn, where
// it does spend the burn, and on its team's turn.
func TestHoldBurnKnowsATeamsTurnIsEachTeammates(t *testing.T) {
	before := burnInput(t, teamBurnWindow(2, "end"))
	if got := rules.Resolve(before); got.Absorbed() {
		t.Errorf("the end step before the team's turn: got %+v, want an escalation", got)
	}
	if d := heuristicPick(t, before); before.Moves[d.Index].Kind != legal.KindCast {
		t.Errorf("the heuristic chose %q (%s), want it to cast", before.Moves[d.Index].Label, d.Reason)
	}
	for _, step := range []string{"upkeep", "precombat_main", "end"} {
		if got := rules.Resolve(burnInput(t, teamBurnWindow(0, step))); got.Absorbed() {
			t.Errorf("the team's own %s: got %+v, want an escalation", step, got)
		}
	}
	// The other team's quiet windows are held as at any table.
	if got := rules.Resolve(burnInput(t, teamBurnWindow(2, "upkeep"))); got.Rule != rules.RuleHoldBurn {
		t.Errorf("the other team's upkeep: got %+v, want a hold-burn pass", got)
	}
	// Teams with separate turns (Emperor) send no active_team.
	v := teamBurnWindow(0, "upkeep")
	v.Turn.ActiveTeam = 0
	if got := rules.Resolve(burnInput(t, v)); got.Rule != rules.RuleHoldBurn {
		t.Errorf("a teammate's separate turn: got %+v, want a hold-burn pass", got)
	}
}
