package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_spread_chips_test.go pins #7943's Config.SpreadAttritionChips:
// the attrition plan sends no line that trades nothing at a seat far
// behind the table; the attack prices decide instead.

// chipBoard: my three 3/3s against three seats on 40. Seat 1 has
// nothing (the open seat the attrition plan tries first); seats 2 and 3
// each have a 1/1 that can only chump, and more on the table, so they
// lead the threat read.
func chipBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	for i := 1; i < 4; i++ {
		seats[i].Life = 24
	}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear A", 3, 3),
		creature(cardID(2), 0, "Bear B", 3, 3),
		creature(cardID(3), 0, "Bear C", 3, 3),
		creature(cardID(20), 2, "Elf", 1, 1),
		creature(cardID(30), 3, "Elf", 1, 1),
	}
	for i := 0; i < 6; i++ {
		cards = append(cards, land(cardID(40+i), 2), land(cardID(50+i), 3))
	}
	v := newView(seats, withBattlefield(cards...), withTurn(13, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for _, a := range []int{1, 2, 3} {
		for _, d := range []int{1, 2, 3} {
			moves = append(moves, attackMove(t, 0, cardID(a), d))
		}
	}
	return v, moves
}

// The open seat is far behind the table (threat ×0.43), so the plan
// sends no chip and the per-attacker price decides the attack; switched
// off, the plan sends its chip at the first open seat.
func TestSpreadAttritionChipAtASeatFarBehindIsLeftToThePrice(t *testing.T) {
	v, moves := chipBoard(t)
	in := input(0, v, moves...)
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttritionChips = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") || !strings.Contains(off.Reason, "attrition") {
		t.Fatalf("switch off: decided %q (%s); want the attrition chip at the open seat", got, off.Reason)
	}
	on := decideWith(t, in, nil)
	if strings.Contains(on.Reason, "attrition") || !strings.HasPrefix(on.Reason, "attack:") {
		t.Fatalf("decided %q (%s); want an attack the per-attacker price chose, not the attrition chip", chose(t, in, on), on.Reason)
	}
}

// When the open seat is the one that leads, the chip stays there.
func TestSpreadAttritionChipStaysAtAnOpenLeader(t *testing.T) {
	v, moves := chipBoard(t)
	cards := v.Battlefield.Cards
	for i := 0; i < 12; i++ {
		cards = append(cards, land(cardID(60+i), 1))
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Count: len(cards), Cards: cards}
	in := input(0, v, moves...)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttritionChips = false })
	if a, b := chose(t, in, on), chose(t, in, off); a != b || !strings.Contains(a, "Seat1") || !strings.Contains(on.Reason, "attrition") {
		t.Fatalf("decided %q (%s) with the switch and %q without; want the same attack at the open leader", a, on.Reason, b)
	}
}

// An attacker with a trigger of its own on hitting a player keeps the
// chip at the open seat: its sure damage alone leaves the trigger
// unpriced (#7351's Yuriko, judged-02a5dffd-1664-s1).
func TestSpreadAttritionChipKeepsAHitTrigger(t *testing.T) {
	v, moves := chipBoard(t)
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == cardID(1) {
			v.Battlefield.Cards[i].AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", Draws: 1}}}
		}
	}
	in := input(0, v, moves...)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttritionChips = false })
	if a, b := chose(t, in, on), chose(t, in, off); a != b || !strings.Contains(a, "Seat1") || !strings.Contains(on.Reason, "attrition") {
		t.Fatalf("decided %q (%s) with the switch and %q without; want the same chip at the open seat", a, on.Reason, b)
	}
}
