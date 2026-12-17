package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// crew_payment_test.go — #6663: a crew the board can pay with one
// creature is paid with the cheapest one to tap. Smuggler's Copter's
// crew 1 used to take the biggest creature, so the crew cost the attack
// of a 5/5 and the bot never crewed it.
func TestCrewTakesTheCheapestCreatureThatPaysAlone(t *testing.T) {
	for _, tc := range []struct {
		name      string
		smallSick bool
		want      string
	}{
		{"the smallest creature, not the 5/5", false, "Elf"},
		{"a summoning-sick creature first", true, "Elf"},
	} {
		g := newTable(t)
		active := g.Seats[g.Turn.ActiveSeat]
		clearHand(active)
		copter := battlefieldCard(g, active, game.Card{
			Name: "Smuggler's Copter", TypeLine: "Artifact — Vehicle", ManaCost: "{2}",
			Power: 3, Toughness: 3, OracleID: oracleSmugglersCopter,
		})
		big := creature("Wurm", "{4}{G}", 5, 5)
		bigID := battlefieldCard(g, active, big)
		elf := creature("Elf", "{G}", 2, 2)
		elf.SummonedThisTurn = tc.smallSick
		elfID := battlefieldCard(g, active, elf)
		names := map[string]string{bigID.String(): "Wurm", elfID.String(): "Elf"}
		advanceTo(t, g, game.StepPrecombatMain)

		moves := legal.EnumerateFor(g, active.ID)
		acts := activationsOf(moves, copter)
		if len(acts) != 1 {
			t.Fatalf("%s: want one crew activation, got %v", tc.name, labels(acts))
		}
		ids := crewIDsOf(t, acts[0])
		if len(ids) != 1 || names[ids[0]] != tc.want {
			t.Errorf("%s: crew_ids = %v, want the %s alone", tc.name, ids, tc.want)
		}
		dispatchAll(t, g, active.ID, moves)
	}
}

// A summoning-sick creature is tapped before a ready one even when it is
// the bigger: it could not attack this turn either way.
func TestCrewTakesASummoningSickCreatureBeforeAReadyOne(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	copter := battlefieldCard(g, active, game.Card{
		Name: "Smuggler's Copter", TypeLine: "Artifact — Vehicle", ManaCost: "{2}",
		Power: 3, Toughness: 3, OracleID: oracleSmugglersCopter,
	})
	ready := battlefieldCard(g, active, creature("Elf", "{G}", 1, 1))
	sick := creature("Wurm", "{4}{G}", 5, 5)
	sick.SummonedThisTurn = true
	sickID := battlefieldCard(g, active, sick)
	advanceTo(t, g, game.StepPrecombatMain)

	acts := activationsOf(legal.EnumerateFor(g, active.ID), copter)
	if len(acts) != 1 {
		t.Fatalf("want one crew activation, got %v", labels(acts))
	}
	if ids := crewIDsOf(t, acts[0]); len(ids) != 1 || ids[0] != sickID.String() {
		t.Errorf("crew_ids = %v, want the summoning-sick Wurm (%s), not the Elf (%s)", ids, sickID, ready)
	}
}
