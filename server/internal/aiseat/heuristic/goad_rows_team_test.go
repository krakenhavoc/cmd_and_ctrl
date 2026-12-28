package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_rows_team_test.go pins #9601 (data138): Laurine's activated goad at
// a Two-Headed Giant table (seed 13581201 turns 6 and 10) went at the
// teammate's 12/12, and at the other team's creatures, whose attacks could
// only come at the bot's team; and in the opponents' end step, where the
// goad ended before the creature had a combat. Config.TeamGoadRows and
// Config.LateGoadRowsIdle.

// laurineGoadAt is seat 0 with Laurine and a Mercenary to sacrifice,
// priority in its hands, goading target at a table built by seats, with
// the given active seat and step. extra joins the battlefield.
func laurineGoadAt(t *testing.T, seats []protocol.PlayerView, active int, step string, target protocol.CardView, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	l, m := laurine(cardID(1)), mercenary(cardID(2))
	bf := append([]protocol.CardView{l, m, target, land(cardID(700), 0), land(cardID(701), 0)}, extra...)
	v := newView(seats, withBattlefield(bf...), withTurn(10, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), tapMove(t, l.InstanceID, m.InstanceID, target.InstanceID, "goad it"))
}

func noTeamGoadRows(c *heuristic.Config)    { c.TeamGoadRows = false }
func noLateGoadRows(c *heuristic.Config)    { c.LateGoadRowsIdle = false }
func noGoadRowSwitches(c *heuristic.Config) { c.TeamGoadRows, c.LateGoadRowsIdle = false, false }

// The teammate's Arixmethes never attacks the bot's team: the goad only
// forces an attack the team was making anyway.
func TestA2HGGoadRowSparesTheTeammatesCreature(t *testing.T) {
	arix := creature(cardID(3), 1, "Arixmethes, Slumbering Isle", 12, 12)
	in := laurineGoadAt(t, teamSeats(25, 2), 0, "precombat_main", arix)
	on := rankValue(t, heuristic.New(), in, "goad it")
	off := rankValue(t, withConfig(noTeamGoadRows), in, "goad it")
	if on >= 0 || off <= 0 {
		t.Errorf("2HG, the teammate's 12/12: %.2f with the switch, %.2f without; want below passing, and above it off", on, off)
	}
}

// The other team's 7/7 can only attack the bot's team, and nobody on it
// holds a 7/7: the goad sends it at the team's shared life.
func TestA2HGGoadRowOfAnAttackTheTeamCantHoldIsPassed(t *testing.T) {
	valg := creature(cardID(3), 2, "Valgavoth", 7, 7)
	in := laurineGoadAt(t, teamSeats(25, 16), 2, "precombat_main", valg)
	on := rankValue(t, heuristic.New(), in, "goad it")
	off := rankValue(t, withConfig(noTeamGoadRows), in, "goad it")
	if on >= 0 || off <= 0 {
		t.Errorf("2HG, the other team's 7/7: %.2f with the switch, %.2f without; want below passing, and above it off", on, off)
	}
}

// Guard: the teammate's untapped 8/8 holds the 7/7 under shared blocks,
// so the goad keeps its blocker share.
func TestA2HGGoadRowIntoTheTeammatesHolderKeepsItsBlockerShare(t *testing.T) {
	valg := creature(cardID(3), 2, "Valgavoth", 7, 7)
	hydra := creature(cardID(4), 1, "Hydra Omnivore", 8, 8)
	held := rankValue(t, heuristic.New(), laurineGoadAt(t, teamSeats(25, 16), 2, "precombat_main", valg, hydra), "goad it")
	// The same 8/8 on the other team's side holds nothing for the bot.
	hydra.Controller = seatID(3).String()
	open := rankValue(t, heuristic.New(), laurineGoadAt(t, teamSeats(25, 16), 2, "precombat_main", valg, hydra), "goad it")
	if held <= open {
		t.Errorf("2HG, a 7/7: %.2f when the teammate's 8/8 holds it, %.2f when nobody does; want the blocker share kept", held, open)
	}
}

// Guard: at a free-for-all table both switches leave the price alone.
func TestAFreeForAllGoadRowIsUnchanged(t *testing.T) {
	ogre := creature(cardID(3), 1, "Ogre", 7, 7)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	in := laurineGoadAt(t, seats, 1, "precombat_main", ogre)
	on := rankValue(t, heuristic.New(), in, "goad it")
	off := rankValue(t, withConfig(noGoadRowSwitches), in, "goad it")
	if on != off || on <= 0 {
		t.Errorf("free-for-all: %.2f with the switches, %.2f without; want the same, above passing", on, off)
	}
}

// In the end step of the turn just before the bot's, the goad ends at the
// start of the bot's turn, before the creature has a combat.
func TestAGoadRowAfterTheLastCombatBeforeTheBotsTurnIsPassed(t *testing.T) {
	ogre := creature(cardID(3), 1, "Ogre", 7, 7)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	for _, tc := range []struct {
		name   string
		active int
		step   string
		late   bool
	}{
		{"seat 3's end step, the bot next", 3, "end", true},
		{"seat 3's second main", 3, "postcombat_main", true},
		{"seat 3's first main: seat 1's creature attacks this combat", 3, "precombat_main", false},
		{"seat 1's end step: seats 2 and 3 still to come", 1, "end", false},
	} {
		in := laurineGoadAt(t, seats, tc.active, tc.step, ogre)
		on := rankValue(t, heuristic.New(), in, "goad it")
		off := rankValue(t, withConfig(noLateGoadRows), in, "goad it")
		switch {
		case tc.late && (on >= 0 || off <= 0):
			t.Errorf("%s: %.2f with the switch, %.2f without; want below passing, and above it off", tc.name, on, off)
		case !tc.late && on != off:
			t.Errorf("%s: %.2f with the switch, %.2f without; want the same", tc.name, on, off)
		}
	}
	// 2HG: the opponents' end step, the bot's team next.
	in := laurineGoadAt(t, teamSeats(34, 16), 2, "end", creature(cardID(3), 2, "Demon", 5, 5))
	next := 0
	in.View.Turn.NextSeat = &next
	if on := rankValue(t, withConfig(noTeamGoadRows), in, "goad it"); on >= 0 {
		t.Errorf("2HG, the opponents' end step: %.2f, want below passing", on)
	}
}
