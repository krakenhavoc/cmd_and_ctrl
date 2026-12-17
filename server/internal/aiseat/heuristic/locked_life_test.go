package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// locked_life_test.go — #6762: a seat under Teferi's Protection (its life
// total locked, protection from everything) is not attacked. B 13106
// round 8: Dragonlord Atarka and Jegantha went "all-in for the kill" at
// a protected seat on 12.

func teferisProtection(p *protocol.PlayerView) {
	p.LifeTotalLocked = true
	p.Keywords = []string{"protection from everything"}
}

func TestLockedSeatIsNotAttacked(t *testing.T) {
	dragon := creature(cardID(1), 0, "Dragonlord Atarka", 8, 8)
	v := newView([]protocol.PlayerView{
		newSeat(0),
		newSeat(1, withLife(6), teferisProtection),
		newSeat(2, withLife(30)),
	}, withBattlefield(dragon), withTurn(8, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
	old := withConfig(func(c *heuristic.Config) { c.ReadLockedLife = false })
	if i, why := decideOn(t, old, v, moves...); i != 1 {
		t.Fatalf("back-out chose %q (%s); want it to reproduce the all-in at the protected seat", moves[i].Label, why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose %q (%s); want the open seat that takes the damage", moves[i].Label, why)
	}
}

// A life total locked without protection (Platinum Emperion) still takes
// damage, so commander damage can count; the seat is only no longer a
// kill by life.
func TestLockedLifeAloneIsNoKillByLife(t *testing.T) {
	dragon := creature(cardID(1), 0, "Dragonlord Atarka", 8, 8)
	v := newView([]protocol.PlayerView{
		newSeat(0),
		newSeat(1, withLife(6), func(p *protocol.PlayerView) { p.LifeTotalLocked = true }),
		newSeat(2, withLife(7)),
	}, withBattlefield(dragon), withTurn(8, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose %q (%s); want the kill at the seat whose life can change", moves[i].Label, why)
	}
}
