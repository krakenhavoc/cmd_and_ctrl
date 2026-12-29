package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// curse_team_test.go pins data158's Config.CurseSparesTeammate (#10040):
// at Two-Headed Giant a Curse never goes on the bot's teammate.

func noCurseSparesTeammate(c *heuristic.Config) { c.CurseSparesTeammate = false }

// curseTeamBoard is curseBoard at a Two-Headed Giant table: the bot is
// seat 0 and its teammate seat 1, on one life total; seats 2 and 3 are
// the other team.
func curseTeamBoard(t *testing.T, ours, theirs int) aiseat.Input {
	t.Helper()
	c := spell(cardID(1), 0, "Curse of Opulence", "{R}")
	c.TypeLine = "Enchantment — Aura Curse"
	seats := teamSeats(ours, theirs)
	seats[0].Hand.Cards = []protocol.CardView{c}
	v := newView(seats, withBattlefield(swamps(4, 40)...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic0", playerTarget(0)),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic1", playerTarget(1)),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic2", playerTarget(2)),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic3", playerTarget(3)),
	)
}

// Seed 15820805, turn 7: the team on 20 against 9, and the Curse went on
// the teammate (+3.00) over either opponent (+2.88).
func TestACurseNeverGoesOnTheTeammate(t *testing.T) {
	in := curseTeamBoard(t, 20, 9)
	const mate = "Cast Curse of Opulence targeting heuristic1"
	on := rankValue(t, heuristic.New(), in, mate)
	off := rankValue(t, withConfig(noCurseSparesTeammate), in, mate)
	if on >= 0 {
		t.Errorf("a Curse on the teammate at %.2f, want below passing", on)
	}
	if off <= 0 {
		t.Errorf("with the switch off a Curse on the teammate at %.2f, want the old price above passing", off)
	}
	if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got == mate || got == "Cast Curse of Opulence targeting heuristic0" {
		t.Errorf("the heuristic chose %q, want the Curse on the other team or a pass", got)
	}
}

// Guard: the other team's seats keep the price they had.
func TestACurseOnTheOtherTeamKeepsItsPrice(t *testing.T) {
	in := curseTeamBoard(t, 20, 30)
	for _, l := range []string{"Cast Curse of Opulence targeting heuristic2", "Cast Curse of Opulence targeting heuristic3"} {
		on, off := rankValue(t, heuristic.New(), in, l), rankValue(t, withConfig(noCurseSparesTeammate), in, l)
		if on != off {
			t.Errorf("%s: %.3f with the switch, %.3f without; want the same", l, on, off)
		}
	}
}

// Guard: at a free-for-all table seat 1 is an opponent and may be cursed.
func TestAFreeForAllCurseStillGoesOnSeatOne(t *testing.T) {
	in := curseBoard(t, 40, 30, 25)
	const one = "Cast Curse of Opulence targeting heuristic1"
	on, off := rankValue(t, heuristic.New(), in, one), rankValue(t, withConfig(noCurseSparesTeammate), in, one)
	if on != off || on <= 0 {
		t.Errorf("free-for-all seat 1: %.3f with the switch, %.3f without; want the same, above passing", on, off)
	}
}
