package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_teammate_test.go pins #10134 (data167) under
// Config.TapsSpareTeammate: no tap row taps the bot's teammate's
// creature. Archenemy seed 16730701, turn 7: in its teammate's upkeep,
// Drowner of Hope tapped that teammate's The Ur-Dragon (+2.32) and
// Jegantha (+1.65), and priced the archenemy's own The Ur-Dragon at
// −1.11 (#10044's tapsOwn now refuses that tap-only row). Emperor seed
// 16720303, turn 7: Laser Screwdriver's declared tap row did the same.

// tapTeamBoard is the seed's board, cut down: the bot is seat 2 with a
// tapper, seat 0 the archenemy (team 1), seats 1–3 one team (team 2),
// in seat 1's upkeep. Each seat has a 10/10.
func tapTeamBoard(t *testing.T, teams bool) aiseat.Input {
	t.Helper()
	tapper := creature(cardID(1), 2, "Drowner of Hope", 5, 5, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Eldrazi"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: drownerRow}}
	})
	dragon := func(id string, seat int) protocol.CardView {
		return creature(id, seat, "The Ur-Dragon", 10, 10, func(c *protocol.CardView) {
			c.TypeLine = "Legendary Creature — Dragon Avatar"
			c.ManaCost = "{4}{W}{U}{B}{R}{G}"
			c.Abilities = []string{"flying"}
		})
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(51)), newSeat(1, withLife(35)), newSeat(2, withLife(1)), newSeat(3, withLife(35))}
	if teams {
		for i := range seats {
			seats[i].Team = 2
		}
		seats[0].Team = 1
	}
	v := newView(seats, withBattlefield(tapper, dragon(cardID(2), 1), dragon(cardID(3), 0)), withTurn(7, 1, "upkeep"))
	if teams {
		v.Archenemy = &protocol.ArchenemyView{Archenemy: seatID(0).String()}
	}
	v.Turn.PriorityHolder = 2
	in := input(2, v, passMove(2),
		giantKillerMove(t, tapper.InstanceID, cardID(2), "tap the teammate's The Ur-Dragon"),
		giantKillerMove(t, tapper.InstanceID, cardID(3), "tap the archenemy's The Ur-Dragon"))
	for i := 1; i < len(in.Moves); i++ {
		in.Moves[i].Player = seatID(2)
	}
	return in
}

func TestATapperNeverTapsItsTeammatesAttacker(t *testing.T) {
	in := tapTeamBoard(t, true)
	const mate = "tap the teammate's The Ur-Dragon"
	if v := rankValue(t, heuristic.New(), in, mate); v >= 0 {
		t.Errorf("tapping the teammate's attacker in its upkeep priced %.2f, want below passing", v)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == mate {
		t.Errorf("the heuristic chose %q, want anything but its teammate's attacker", got)
	}
	// Without the switch the teammate reads as an opponent, as before.
	if v := rankValue(t, withConfig(noTapsSpareTeammate), in, mate); v <= 0 {
		t.Errorf("with TapsSpareTeammate off the teammate's attacker priced %.2f, want the old price above passing", v)
	}
}

// Guard: at a free-for-all table seat 1 is an opponent about to attack,
// and the tap keeps its price.
func TestAFreeForAllTapperStillTapsTheActiveAttacker(t *testing.T) {
	in := tapTeamBoard(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "tap the teammate's The Ur-Dragon" {
		t.Errorf("free-for-all: the heuristic chose %q, want the tap of the active player's attacker", got)
	}
}

// Emperor seed 16720303, turn 7: in its teammate's upkeep the emperor's
// Laser Screwdriver tapped that teammate's Giggling Skitterspike
// (+1.51). The row isn't tap-only text ({T} also makes mana), but its
// "Tap target artifact" declares it only taps (tap_entries.go).
func TestADeclaredTapRowNeverTapsTheTeammatesAttacker(t *testing.T) {
	in := tapTeamBoard(t, true)
	entry := []protocol.TargetPurposeView{{Taps: "tap"}}
	v := &in.View
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		switch c.InstanceID {
		case cardID(1):
			c.Name = "Laser Screwdriver"
			c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: "{1}, {T}: Tap target artifact.", ManaCost: "{1}", TapCost: true,
				Purpose: &protocol.PurposeView{Targets: &entry}}}
		case cardID(2), cardID(3):
			c.TypeLine = "Artifact Creature — Construct"
		}
	}
	const mate = "tap the teammate's The Ur-Dragon"
	if v := rankValue(t, heuristic.New(), in, mate); v >= 0 {
		t.Errorf("a declared tap of the teammate's attacker priced %.2f, want below passing", v)
	}
	if v := rankValue(t, withConfig(noTapsSpareTeammate), in, mate); v <= 0 {
		t.Errorf("with TapsSpareTeammate off the declared tap priced %.2f, want the old price above passing", v)
	}
}
