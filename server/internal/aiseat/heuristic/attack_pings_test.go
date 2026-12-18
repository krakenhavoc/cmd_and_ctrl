package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_pings_test.go — #6724: Hellrider's pings count in the bot's own
// swing (Config.AttackPings).

func hellrider(id string) protocol.CardView {
	c := creature(id, 0, "Hellrider", 3, 3, keywords("haste"))
	c.Colors = []string{"R"}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		Fires: "creature_attacks", DamageDefender: 1,
	}}}
	return c
}

// Hellrider and three 2/2s against a seat at 8 behind two 2/2 blockers:
// the blocks stop Hellrider and a Goblin, so 4 connects; the four pings
// make it 8.
func pingBoard(extra ...protocol.CardView) protocol.GameView {
	cards := append([]protocol.CardView{
		hellrider(cardID(1)),
		creature(cardID(2), 0, "Goblin", 2, 2),
		creature(cardID(3), 0, "Goblin", 2, 2),
		creature(cardID(4), 0, "Goblin", 2, 2),
		creature(cardID(100), 1, "Bear", 2, 2),
		creature(cardID(101), 1, "Bear", 2, 2),
	}, extra...)
	return newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(8)), newSeat(2, withLife(0))},
		withBattlefield(cards...), withTurn(8, 0, "declare_attackers"))
}

func pingMoves(t *testing.T) []legal.Move {
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 4; i++ {
		moves = append(moves, attackMove(t, 0, cardID(i), 1))
	}
	return moves
}

func TestHellridersPingsMakeTheSwingLethal(t *testing.T) {
	in := input(0, pingBoard(), pingMoves(t)...)
	on := decideWith(t, in, nil)
	if got := chose(t, in, on); !strings.Contains(got, "Seat1") || !strings.Contains(on.Reason, "for the kill") {
		t.Fatalf("decided %q (%s); want the all-in swing at Seat1", got, on.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackPings = false })
	if strings.Contains(off.Reason, "for the kill") {
		t.Fatalf("knob off: %q; without the pings the swing is 4 of 8", off.Reason)
	}
}

// Torbran makes each red ping 3: Hellrider and one 2/2 against a seat at
// 8 behind one blocker connect for 2 or 3, and the two pings add 6.
func TestTorbranAmplifiesThePings(t *testing.T) {
	torbran := creature(cardID(5), 0, "Torbran, Thane of Red Fell", 2, 4, sick())
	torbran.Colors = []string{"R"}
	torbran.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "R"}}
	cards := []protocol.CardView{
		hellrider(cardID(1)),
		creature(cardID(2), 0, "Goblin", 2, 2),
		torbran,
		creature(cardID(100), 1, "Wall", 0, 6, keywords("defender")),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(8)), newSeat(2, withLife(0))},
		withBattlefield(cards...), withTurn(8, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1))
	on := decideWith(t, in, nil)
	if !strings.Contains(on.Reason, "for the kill") {
		t.Fatalf("decided %q (%s); want the all-in swing: 4 through and 6 from the pings", chose(t, in, on), on.Reason)
	}
}
