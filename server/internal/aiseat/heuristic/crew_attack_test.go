package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crew_attack_test.go — the round 7 sweep (144 all-heuristic games on 48
// decks dealt from the dump): the bot cast ten different Vehicles and
// crewed none of them, in 0 of 34 seat-games with a crew on offer. A crew
// before its own attackers is now priced by the crewed Vehicle's attack.

// crewBoard is the bot's precombat main phase on round 8 with Thopter
// Fabricator (a 4/4 Vehicle, Crew 2) and a 2/2 to crew it, against an
// opponent at 40 whose only creature is `blocker`.
func crewBoard(blocker protocol.CardView, opts ...viewOpt) protocol.GameView {
	all := append([]viewOpt{
		withBattlefield(vehicle(cardID(1), 0, false), creature(cardID(2), 0, "Thopter", 2, 2), blocker),
		withTurn(8, 0, "precombat_main"),
		withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup"),
	}, opts...)
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, all...)
}

func TestTheBotCrewsAVehicleThatAttacksForMoreThanItsCrew(t *testing.T) {
	// A 2/2 into a 2/2 trades or is chumped; the 4/4 Vehicle eats it.
	v := crewBoard(creature(cardID(5), 1, "Bear", 2, 2))
	move := crewMove(t, 0, cardID(1), cardID(2))
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("the bot chose %q: a 4/4 crewed by a 2/2 attacks for more than the 2/2 does", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceCrewAttacks = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Fatalf("with PriceCrewAttacks off the bot chose %q; the control needs the flat crew price that never cleared passing", got)
	}
}

func TestTheBotDoesNotCrewAVehicleThatCannotAttack(t *testing.T) {
	entered := withLog(protocol.LogEvent{Kind: protocol.LogZone, Turn: 8, CardID: cardID(1), OldZone: "stack", NewZone: "battlefield"})
	tapped := func(v *protocol.GameView) { v.Battlefield.Cards[0].Tapped = true }
	for _, tc := range []struct {
		name string
		opt  viewOpt
	}{
		{"it entered this turn (CR 302.6)", entered},
		{"it is tapped", tapped},
	} {
		v := crewBoard(creature(cardID(5), 1, "Bear", 2, 2), tc.opt)
		in := input(0, v, passMove(0), crewMove(t, 0, cardID(1), cardID(2)))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
			t.Errorf("%s: the bot chose %q", tc.name, got)
		}
	}
	// An entry on an earlier turn does not count.
	v := crewBoard(creature(cardID(5), 1, "Bear", 2, 2),
		withLog(protocol.LogEvent{Kind: protocol.LogZone, Turn: 7, CardID: cardID(1), OldZone: "stack", NewZone: "battlefield"}))
	move := crewMove(t, 0, cardID(1), cardID(2))
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("a Vehicle that entered last turn: the bot chose %q", got)
	}
}

func TestTheBotDoesNotCrewAVehicleIntoABlockerThatKillsIt(t *testing.T) {
	// A 6/6 on the other side kills the Vehicle and survives.
	v := crewBoard(creature(cardID(5), 1, "Giant", 6, 6))
	in := input(0, v, passMove(0), crewMove(t, 0, cardID(1), cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: the crewed Vehicle only walks into a 6/6", got)
	}
}

func withLog(events ...protocol.LogEvent) viewOpt {
	return func(v *protocol.GameView) { v.Log = append(v.Log, events...) }
}
