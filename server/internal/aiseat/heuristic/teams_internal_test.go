package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teamTurnInput is a 2HG table (seats 0 and 1 team 1, 2 and 3 team 2) on
// the turn the wire names seat `active` active, at `step`, seen by `me`.
func teamTurnInput(me, active int, step string, next *int) aiseat.Input {
	ids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}
	v := protocol.GameView{State: "active"}
	for i, id := range ids {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 30, Team: 1 + i/2})
	}
	v.Turn = protocol.TurnView{ActiveSeat: active, Step: step, ActiveTeam: 1 + active/2, NextSeat: next}
	return aiseat.Input{View: v, Seat: ids[me]}
}

// CR 805.4: under shared team turns both players of the active team are
// active players, though the wire names only the team's primary seat.
func TestTheTeamsTurnIsTheBotsOwn(t *testing.T) {
	on, off := NewWithConfig(DefaultConfig()), func() *Policy {
		c := DefaultConfig()
		c.TeamAware = false
		return NewWithConfig(c)
	}()
	if st := on.newState(teamTurnInput(1, 0, "precombat_main", nil)); !st.myTurn {
		t.Error("seat 1 on its team's turn: myTurn false")
	}
	if st := on.newState(teamTurnInput(1, 2, "precombat_main", nil)); st.myTurn {
		t.Error("seat 1 on the other team's turn: myTurn true")
	}
	if st := off.newState(teamTurnInput(1, 0, "precombat_main", nil)); st.myTurn {
		t.Error("switch off: myTurn true on the teammate's turn; the test no longer shows the difference")
	}
	// The other team's end step, with the bot's team next (its primary
	// seat 0): the untap ahead is the bot's own.
	zero := 0
	if st := on.newState(teamTurnInput(1, 2, "end", &zero)); !st.beforeMyUntap {
		t.Error("seat 1 before its team's untap: beforeMyUntap false")
	}
	if st := on.newState(teamTurnInput(1, 2, "precombat_main", nil)); !st.isActive(st.view.Seats[3].ID) {
		t.Error("seat 3 on its team's turn is not active")
	}
}
