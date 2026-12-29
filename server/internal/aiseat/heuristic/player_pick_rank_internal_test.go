package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_pick_rank_internal_test.go pins Config.PlayerPickRanksOpponents
// (player_pick_rank.go) at a four-seat free-for-all seen by seat 0.

func rankSeat(i int) string {
	return uuid.MustParse("00000000-0000-0000-0000-0000000027a" + string(rune('0'+i))).String()
}

// rankTable gives seat 1 nothing, seat 2 one 3/3 and seat 3 three 5/5s, so
// the threat ranking is 3, 2, 1 against the seat order 1, 2, 3.
func rankTable(t *testing.T, cfg Config) *state {
	t.Helper()
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 6, Step: "precombat_main"}}
	for i := range 4 {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: rankSeat(i), Seat: i, Life: 30,
			Hand: protocol.ZoneView{Kind: "hand", Count: 4}})
	}
	add := func(seat, p int) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{InstanceID: uuid.NewString(), Name: "Beast",
			TypeLine: "Creature — Beast", Controller: rankSeat(seat), Owner: rankSeat(seat), Power: p, Toughness: p})
	}
	add(2, 3)
	for range 3 {
		add(3, 5)
	}
	return NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(rankSeat(0))})
}

// The Lord of Pain's "another target player" with the leader the caster, so
// no legal pick (audit seed 2799206, turn 8): the two other opponents were
// priced the same, and the lower seat took the damage.
func TestAnUndeclaredPlayerHarmGoesByThreatNotSeat(t *testing.T) {
	pick := func(i int) []targetRef { return []targetRef{{Kind: "player", ID: rankSeat(i)}} }
	cfg := DefaultConfig()
	st := rankTable(t, cfg)
	if st.leader != rankSeat(3) {
		t.Fatalf("the leader is %s, want seat 3", st.leader)
	}
	one, two := st.targetsValue(cfg, pick(1)), st.targetsValue(cfg, pick(2))
	if two <= one {
		t.Errorf("seat 2 (one 3/3) priced %.4f against seat 1 (nothing) %.4f, want seat 2", two, one)
	}
	if lead := st.targetsValue(cfg, pick(3)); lead <= two {
		t.Errorf("the leader priced %.4f, not above seat 2's %.4f", lead, two)
	}
	if me := st.targetsValue(cfg, pick(0)); me >= 0 {
		t.Errorf("the bot itself priced %.4f", me)
	}
	off := DefaultConfig()
	off.PlayerPickRanksOpponents = false
	st = rankTable(t, off)
	if a, b := st.targetsValue(off, pick(1)), st.targetsValue(off, pick(2)); a != b {
		t.Errorf("switch off: seats 1 and 2 priced %.4f and %.4f; the test no longer shows the tie", a, b)
	}
}
