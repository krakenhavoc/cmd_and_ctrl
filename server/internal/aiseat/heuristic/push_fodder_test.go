package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_fodder_test.go — #8500 (Config.PushSparesPower): the attackers an
// all-in kill feeds to the seat's chump blockers are its smallest. Cut
// down from bot187's seed 1875, round 11, seat 2: four 1/1 Fractals kill
// the seat on 1 behind three chump blockers, and Niv-Mizzet's 5 in the
// air with the two 2/2s past three ground blockers kill the seat on 8.

func TestPushFeedsTheSmallestAttackersToChumpBlockers(t *testing.T) {
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Deekah, Fractal Theorist", 3, 3),
		creature(cardID(2), 0, "Fractal", 3, 3),
		creature(cardID(3), 0, "Fractal", 3, 3),
		creature(cardID(4), 0, "Fractal", 2, 2),
		creature(cardID(5), 0, "Fractal", 2, 2),
		creature(cardID(6), 0, "Fractal", 1, 1),
		creature(cardID(7), 0, "Fractal", 1, 1),
		creature(cardID(8), 0, "Fractal", 1, 1),
		creature(cardID(9), 0, "Fractal", 1, 1),
		creature(cardID(10), 0, "Niv-Mizzet, Parun", 5, 5, keywords("flying")),
		// The seat on 1: three chump blockers.
		creature(cardID(21), 1, "Sun Titan", 6, 6),
		creature(cardID(22), 1, "Kokusho, the Evening Star", 5, 5, keywords("flying")),
		creature(cardID(23), 1, "Elas il-Kor, Sadistic Pilgrim", 2, 2, keywords("deathtouch")),
		// The seat on 8: three ground blockers.
		creature(cardID(31), 2, "Grumgully, the Generous", 3, 3),
		creature(cardID(32), 2, "Herd Baloth", 5, 5),
		creature(cardID(33), 2, "Fertilid", 3, 3),
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(30)),
		newSeat(1, withLife(1)),
		newSeat(2, withLife(8)),
	}, withBattlefield(bf...), withTurn(11, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 10; i++ {
		for seat := 1; seat <= 2; seat++ {
			moves = append(moves, attackMove(t, 0, cardID(i), seat))
		}
	}
	old := withConfig(func(c *heuristic.Config) { c.PushSparesPower = false })
	if i, why := decideOn(t, old, v, moves...); i != 1 {
		t.Fatalf("back-out chose %q (%s); want it to reproduce Deekah at the seat on 1", moves[i].Label, why)
	}

	// Declare what the bot picks, one at a time, until it stops.
	at := map[string][]string{}
	for range 12 {
		i, why := decideOn(t, heuristic.New(), v, moves...)
		m := moves[i]
		if m.Kind == "pass" {
			break
		}
		if m.Type != "declare_attacker" {
			t.Fatalf("chose %q (%s); want an attack or a pass", m.Label, why)
		}
		id, seat := decodeAttacker(t, m), decodeTarget(t, m)
		at[seat] = append(at[seat], id)
		for k := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[k]; c.InstanceID == id {
				c.AttackingTarget = seat
				c.Tapped = true
			}
		}
		var rest []legal.Move
		for _, mv := range moves {
			if mv.Kind == "pass" || decodeAttacker(t, mv) != id {
				rest = append(rest, mv)
			}
		}
		moves = rest
	}
	small := map[string]bool{cardID(6): true, cardID(7): true, cardID(8): true, cardID(9): true}
	if got := at[seatID(1).String()]; len(got) != 4 {
		t.Fatalf("sent %d at the seat on 1 (%v); want four 1/1s", len(got), got)
	} else {
		for _, id := range got {
			if !small[id] {
				t.Errorf("sent %s at the seat on 1; want only the 1/1 Fractals", id)
			}
		}
	}
	// What is left kills the seat on 8: Niv-Mizzet and at least the two
	// smallest that get past its three blockers.
	if got := at[seatID(2).String()]; len(got) < 5 {
		t.Errorf("sent %d at the seat on 8 (%v); want the second kill", len(got), got)
	}
}
