package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_attack_pumps_test.go — #6724: Goreclaw's attack trigger counts in
// the bot's own swing (Config.OwnAttackPumps).

func goreclaw(id string) protocol.CardView {
	c := creature(id, 0, "Goreclaw, Terror of Qal Sisma", 4, 3)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		Fires: "self_attacks", TeamPump: &protocol.PumpView{Power: 1, Toughness: 1, Keywords: []string{"trample"}}, TeamPumpMinPower: 4,
	}}}
	return c
}

// judged-88b1c169-1161-s3 in small: Goreclaw, two 5-power creatures and
// a 2/1 against a seat at 10 behind a 0/5 wall and a 2/1. Unpumped, the
// two blockers stop both 5s: 6 through. Pumped, the three big ones are
// tramplers a point bigger: the wall absorbs 5 of a 6, and the swing
// connects for 12.
func goreclawBoard(step string) protocol.GameView {
	cards := []protocol.CardView{
		goreclaw(cardID(1)),
		creature(cardID(2), 0, "Polukranos", 5, 5),
		creature(cardID(3), 0, "Bristling Hydra", 5, 4),
		creature(cardID(4), 0, "Eternal Witness", 2, 1),
		creature(cardID(100), 1, "Wall", 0, 5, keywords("defender")),
		creature(cardID(101), 1, "Thalia", 2, 1),
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(14)), newSeat(1, withLife(10)), newSeat(2, withLife(0))},
		withBattlefield(cards...), withTurn(8, 0, step))
}

func TestGoreclawsPumpMakesTheSwingLethal(t *testing.T) {
	v := goreclawBoard("declare_attackers")
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 4; i++ {
		moves = append(moves, attackMove(t, 0, cardID(i), 1))
	}
	in := input(0, v, moves...)
	on := decideWith(t, in, nil)
	if got := chose(t, in, on); !strings.Contains(got, "Seat1") || !strings.Contains(on.Reason, "for the kill") {
		t.Fatalf("decided %q (%s); want the lethal swing at Seat1", got, on.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.OwnAttackPumps = false })
	if strings.Contains(off.Reason, "for the kill") {
		t.Fatalf("knob off: %q; the unpumped swing is 6 of 10, not lethal", off.Reason)
	}
}
