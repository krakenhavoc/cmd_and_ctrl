package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_losses_internal_test.go pins Config.TeamLosses' player picks
// (data119, team_losses.go): a drain and graveyard hate never pick the
// teammate. Seats 0 and 1 are team 1, seats 2 and 3 team 2.

func lossSeat(i int) uuid.UUID {
	return uuid.MustParse("00000000-0000-0000-0000-00000000119" + string(rune('0'+i)))
}

// lossState is a 2HG table with every seat's graveyard holding two
// creature cards, team 1 on 10 life and team 2 on 20, seen by seat 0 with
// TeamLosses on or off.
func lossState(t *testing.T, on bool, board ...protocol.CardView) (*state, Config) {
	t.Helper()
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 5, Step: "precombat_main"}}
	for i := range 4 {
		id := lossSeat(i).String()
		gy := []protocol.CardView{
			{InstanceID: uuid.NewString(), Name: "Bear", TypeLine: "Creature — Bear", Owner: id},
			{InstanceID: uuid.NewString(), Name: "Ogre", TypeLine: "Creature — Ogre", Owner: id},
		}
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id, Seat: i, Team: 1 + i/2, Life: 10 + 10*(i/2),
			Graveyard: protocol.ZoneView{Kind: "graveyard", Owner: id, Count: len(gy), Cards: gy}})
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Count: len(board), Cards: board}
	c := DefaultConfig()
	c.TeamLosses = on
	return NewWithConfig(c).newState(aiseat.Input{View: v, Seat: lossSeat(0)}), c
}

func playerRef(i int) []targetRef { return []targetRef{{Kind: "player", ID: lossSeat(i).String()}} }

// data119 seeds 1190003, 1190005, 1190007: graveyard hate exiled the
// teammate's graveyard, as full as either opponent's.
func TestGraveyardHateNeverPicksTheTeammate(t *testing.T) {
	st, cfg := lossState(t, true)
	mate, opp := st.graveyardHateValue(cfg, playerRef(1)), st.graveyardHateValue(cfg, playerRef(2))
	if mate >= 0 || mate >= opp {
		t.Errorf("the teammate's graveyard scored %.2f against the opponent's %.2f, want a cost", mate, opp)
	}
	off, offCfg := lossState(t, false)
	if v := off.graveyardHateValue(offCfg, playerRef(1)); v <= 0 {
		t.Errorf("switch off: the teammate's graveyard scored %.2f; the test no longer shows the difference", v)
	}
}

// data119 seed 1190106: a death drain's "target player" picked the
// teammate, the opponent "closest to dead" by the team's own low life. Under
// the shared life (CR 810.9) the drain moves nothing.
func TestADrainNeverPicksTheTeammate(t *testing.T) {
	src := protocol.CardView{InstanceID: uuid.NewString(), Name: "Blood Artist", TypeLine: "Creature — Vampire",
		Controller: lossSeat(0).String(), Owner: lossSeat(0).String(),
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			DeathPayoff: true, LifeGain: 1, Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}}
	ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: lossSeat(0).String(), Source: src.InstanceID}
	for _, on := range []bool{true, false} {
		st, cfg := lossState(t, on, src)
		mate, ok := st.drainTargetValue(cfg, ch, playerRef(1))
		opp, _ := st.drainTargetValue(cfg, ch, playerRef(3))
		if !ok {
			t.Fatal("the drain pick is not priced")
		}
		if on && mate >= opp {
			t.Errorf("the teammate scored %.2f against the opponent's %.2f, want the opponent", mate, opp)
		}
		if !on && mate <= opp {
			t.Errorf("switch off: the teammate scored %.2f against %.2f; the test no longer shows the difference", mate, opp)
		}
	}
}
