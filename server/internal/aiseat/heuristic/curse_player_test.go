package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// curse_player_test.go is bot132's Config.CursePicksLastingSeat: a Curse
// goes on a seat that keeps it, never on the bot.

// curseBoard is seat 0 in its precombat main phase with Curse of
// Opulence in hand and the given opponents' life totals, a cast at each
// seat on offer (the bot's own included).
func curseBoard(t *testing.T, lives ...int) aiseat.Input {
	t.Helper()
	return curseBoardWith(t, nil, lives...)
}

// curseBoardWith is curseBoard with the Curse declaring purpose (nil for
// none).
func curseBoardWith(t *testing.T, purpose *protocol.PurposeView, lives ...int) aiseat.Input {
	t.Helper()
	c := spell(cardID(1), 0, "Curse of Opulence", "{R}")
	c.TypeLine = "Enchantment — Aura Curse"
	c.Purpose = purpose
	seats := []protocol.PlayerView{newSeat(0, withHand(c))}
	for i, l := range lives {
		seats = append(seats, newSeat(i+1, withLife(l)))
	}
	v := newView(seats, withBattlefield(swamps(4, 40)...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic0", playerTarget(0)),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic1", playerTarget(1)),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic2", playerTarget(2)),
		castMove(t, 0, cardID(1), "Cast Curse of Opulence targeting heuristic3", playerTarget(3)),
	)
	return in
}

func noCursePick(c *heuristic.Config) { c.CursePicksLastingSeat = false }

// A seat on 3 drew the finishing bonus, as if the Curse burned it; the
// Curse leaves with that seat, so it goes on one that lasts.
func TestACurseGoesOnASeatThatKeepsIt(t *testing.T) {
	in := curseBoard(t, 40, 3, 25)
	if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got == "Cast Curse of Opulence targeting heuristic2" {
		t.Errorf("cursed the seat on 3: %q", got)
	}
	if got := in.Moves[decide(t, withConfig(noCursePick), in).Index].Label; got != "Cast Curse of Opulence targeting heuristic2" {
		t.Errorf("switch off: chose %q, want the seat on 3 as before (the test no longer shows the difference)", got)
	}
}

// #9050: a Curse that declares its Aura purpose (Purpose.Aura harm: Curse
// of the Pierced Heart, Tenuous Truce) is priced the same way. The
// PriceAuraPurpose branch priced its player pick as damage again, after
// the lasting-seat price, so it went back on the seat on 3.
func TestACurseThatDeclaresHarmGoesOnASeatThatKeepsIt(t *testing.T) {
	in := curseBoardWith(t, &protocol.PurposeView{Aura: "harm"}, 40, 3, 25)
	const dying = "Cast Curse of Opulence targeting heuristic2"
	if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got == dying {
		t.Errorf("cursed the seat on 3: %q", got)
	}
	noDeclared := func(c *heuristic.Config) { c.DeclaredCursePicksLastingSeat = false }
	for name, off := range map[string]func(*heuristic.Config){"CursePicksLastingSeat": noCursePick, "DeclaredCursePicksLastingSeat": noDeclared} {
		if got := in.Moves[decide(t, withConfig(off), in).Index].Label; got != dying {
			t.Errorf("%s off: chose %q, want the seat on 3 as before (the test no longer shows the difference)", name, got)
		}
	}
	// And it is priced as the undeclared Curse is, seat for seat.
	plain := curseBoard(t, 40, 3, 25)
	for _, l := range []string{"Cast Curse of Opulence targeting heuristic1", dying, "Cast Curse of Opulence targeting heuristic3"} {
		if got, want := rankValue(t, heuristic.New(), in, l), rankValue(t, heuristic.New(), plain, l); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %.2f declared, %.2f undeclared; want the same", l, got, want)
		}
	}
}

// A Curse at the bot itself is declined. (In seed 1320100 game 2 it was
// +0.30 over passing with the switch off; on this small board it is below
// passing either way.)
func TestACurseOnTheBotIsDeclined(t *testing.T) {
	in := curseBoard(t, 40, 30, 25)
	const self = "Cast Curse of Opulence targeting heuristic0"
	on, off := rankValue(t, heuristic.New(), in, self), rankValue(t, withConfig(noCursePick), in, self)
	if on >= 0 {
		t.Errorf("a Curse on the bot at %.2f (%.2f off), want below passing", on, off)
	}
}

// Guard: with every opponent on a lasting life total the Curse is still
// cast, at the same price as before.
func TestACurseAtLastingSeatsKeepsItsPrice(t *testing.T) {
	in := curseBoard(t, 40, 30, 25)
	for _, l := range []string{"Cast Curse of Opulence targeting heuristic1", "Cast Curse of Opulence targeting heuristic3"} {
		on, off := rankValue(t, heuristic.New(), in, l), rankValue(t, withConfig(noCursePick), in, l)
		if on != off {
			t.Errorf("%s: %.2f with the switch, %.2f without; want the same", l, on, off)
		}
	}
	if decide(t, heuristic.New(), in).Index == 0 {
		t.Error("passed with a Curse to cast")
	}
}
