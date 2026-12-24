package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// start_life_reserve_test.go pins #7192's follow-up:
// Config.ScaleReserveLife. ReserveLife (25) is the life under which the
// bot keeps AttackReserve bodies home; at a 20-life table it was under
// it from the first turn. Scaled, a 20-life seat keeps a body home
// under 13.
//
// One 1/1 comes nowhere near killing the bot, so with #7284's
// Config.ReserveYieldsToCrackBack the reserve yields on this board and
// its life bar does not show. These tests are of that bar, so they turn
// the yield off (flatReserve).
func flatReserve(c *heuristic.Config) { c.ReserveYieldsToCrackBack = false }

func reserveBoard(life, start int) protocol.GameView {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(start))},
		withBattlefield(
			creature(cardID(10), 0, "Gorehorn Raider", 4, 4),
			creature(cardID(20), 1, "Goblin", 1, 1),
		),
		withTurn(6, 0, "declare_attackers"),
	)
	v.Settings = &protocol.TableSettingsView{StartingLife: start, CommanderDamage: 21}
	return v
}

func TestDuelOnEighteenSendsItsLastBody(t *testing.T) {
	in := input(0, reserveBoard(18, 20), passMove(0), attackMove(t, 0, cardID(10), 1))
	if got := chose(t, in, decideWith(t, in, flatReserve)); got == "Pass priority" {
		t.Fatal("20-life duel on 18: the 4/4 should attack (18 is above the scaled reserve life, 13)")
	}
	off := decideWith(t, in, func(c *heuristic.Config) { flatReserve(c); c.ScaleReserveLife = false })
	if got := chose(t, in, off); got != "Pass priority" {
		t.Fatalf("switch off: chose %q; want the old reserve (18 is under 25)", got)
	}
}

func TestDuelOnTwelveKeepsItsLastBodyHome(t *testing.T) {
	in := input(0, reserveBoard(12, 20), passMove(0), attackMove(t, 0, cardID(10), 1))
	if got := chose(t, in, decideWith(t, in, flatReserve)); got != "Pass priority" {
		t.Fatalf("20-life duel on 12: chose %q; want the 4/4 home", got)
	}
}

func TestCommanderLifeKeepsTheReserveLife(t *testing.T) {
	in := input(0, reserveBoard(18, 40), passMove(0), attackMove(t, 0, cardID(10), 1))
	if got := chose(t, in, decideWith(t, in, flatReserve)); got != "Pass priority" {
		t.Fatalf("40-life table on 18: chose %q; want the 4/4 home", got)
	}
}
