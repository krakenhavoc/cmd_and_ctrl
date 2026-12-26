package heuristic_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_least_test.go — #6773: the all-in push sends the least power that
// makes the kill, so the rest can make a second one. D 13338 round 9:
// Yahenni (15) went alone at a seat on 2; a 2/2 killed it and the other
// 25 power killed the open seat on 24.

func TestPushSendsTheLeastPowerThatKills(t *testing.T) {
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Yahenni", 15, 13),
		creature(cardID(2), 0, "Edgar", 5, 5),
		creature(cardID(3), 0, "Pawn", 3, 3),
		creature(cardID(4), 0, "Vampire", 2, 2),
		creature(cardID(5), 0, "Vampire", 2, 2),
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(37)),
		newSeat(1, withLife(30)),
		newSeat(2, withLife(2)),
		newSeat(3, withLife(24)),
	}, withBattlefield(bf...), withTurn(9, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 5; i++ {
		for seat := 1; seat <= 3; seat++ {
			moves = append(moves, attackMove(t, 0, cardID(i), seat))
		}
	}
	// #8567's AssignSeparateKills plans both kills before the push is
	// priced (lethal_assign.go), so this pins the push with it off.
	old := withConfig(func(c *heuristic.Config) { c.PushLeastPower = false; c.AssignSeparateKills = false })
	if i, why := decideOn(t, old, v, moves...); i != 2 {
		t.Fatalf("back-out chose %q (%s); want it to reproduce Yahenni at the seat on 2", moves[i].Label, why)
	}
	push := withConfig(func(c *heuristic.Config) { c.AssignSeparateKills = false })
	i, why := decideOn(t, push, v, moves...)
	if i != 11 && i != 14 {
		t.Fatalf("chose %q (%s); want a 2/2 Vampire at the seat on 2", moves[i].Label, why)
	}
	// The Vampire is declared: the other 25 power is the kill at the seat
	// on 24.
	vamp := cardID(4)
	if i == 14 {
		vamp = cardID(5)
	}
	for k := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[k]; c.InstanceID == vamp {
			c.AttackingTarget = seatID(2).String()
			c.Tapped = true
		}
	}
	var rest []legal.Move
	for _, m := range moves {
		if m.Kind == "pass" || decodeAttacker(t, m) != vamp {
			rest = append(rest, m)
		}
	}
	j, why := decideOn(t, push, v, rest...)
	if got := decodeTarget(t, rest[j]); got != seatID(3).String() {
		t.Errorf("then chose %q (%s); want the rest at the seat on 24", rest[j].Label, why)
	}
}

func decodeAttacker(t *testing.T, m legal.Move) string {
	t.Helper()
	var p map[string]string
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	return p["attacker"]
}

func decodeTarget(t *testing.T, m legal.Move) string {
	t.Helper()
	var p map[string]string
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	return p["target"]
}
