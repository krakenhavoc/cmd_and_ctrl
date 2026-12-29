package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// energy_x_mana_9906_test.go — #9906. Sphinx of the Revelation's "{W}{U}{U},
// {T}, Pay X {E}: Draw X cards" was offered at the X the seat's energy
// pays, and the auto-tap then paid {W}{U}{U} with Conversion Apparatus's
// "{T}, Pay {E}{E}{E}: Add three mana", spending energy the X needed: "Not
// enough energy (have 0, need 3)" (seed 8030202, T6, bot290). The auto-tap
// now keeps the X's energy away from the Apparatus, and the offered X is
// the one the mana payment leaves.

const oracleConversionApparatus = "931d3dcb-4bbb-4f1a-95e2-7e315faf4158"

func energyXDrawSource(g *game.Game, p *game.Player) game.Card {
	return lcSource(g, p, game.AbilityCost{Mana: "{W}{U}{U}", EnergyX: true})
}

// With the Apparatus as the only mana, five energy pays {W}{U}{U} with
// three of it and leaves X=2.
func TestEnergyXIsOfferedAtTheEnergyTheManaLeaves(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	src := battlefieldCard(g, active, energyXDrawSource(g, active))
	battlefieldCard(g, active, game.Card{Name: "Conversion Apparatus", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleConversionApparatus})
	advanceTo(t, g, game.StepPrecombatMain)
	giveEnergy(t, g, active, 5)

	moves := legal.EnumerateFor(g, active.ID)
	acts := activationsOf(moves, src)
	if len(acts) != 1 {
		t.Fatalf("want one activation, got %v", labels(acts))
	}
	if x := xValueOf(t, acts[0]); x != 2 {
		t.Errorf("%q is X=%d, want 2: the Apparatus spends 3 of the 5 energy on {W}{U}{U}", acts[0].Label, x)
	}
	dispatchOne(t, g, active.ID, acts[0])
	if e := game.PlayerEnergy(active); e != 0 {
		t.Errorf("energy left %d, want 0", e)
	}
}

// With three energy and the Apparatus the only mana, no energy is left for
// X: the activation is offered at X=0 at most (this source's floor is 0),
// and the engine takes it.
func TestEnergyXIsNotOfferedPastTheEnergyTheManaTakes(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	src := battlefieldCard(g, active, energyXDrawSource(g, active))
	battlefieldCard(g, active, game.Card{Name: "Conversion Apparatus", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleConversionApparatus})
	advanceTo(t, g, game.StepPrecombatMain)
	giveEnergy(t, g, active, 3)

	for _, m := range activationsOf(legal.EnumerateFor(g, active.ID), src) {
		if x := xValueOf(t, m); x != 0 {
			t.Errorf("%q is X=%d, want 0: the Apparatus spends all 3 energy on {W}{U}{U}", m.Label, x)
		}
		dispatchOne(t, g, active.ID, m)
	}
}

// Lands that pay {W}{U}{U} beside the Apparatus: the whole energy is X, and
// the auto-tap leaves the Apparatus untapped.
func TestEnergyXKeepsItsEnergyWhenLandsPay(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	src := battlefieldCard(g, active, energyXDrawSource(g, active))
	apparatus := battlefieldCard(g, active, game.Card{Name: "Conversion Apparatus", TypeLine: "Artifact", ManaCost: "{3}", OracleID: oracleConversionApparatus})
	battlefieldCard(g, active, basic("Plains", "Plains"))
	battlefieldCard(g, active, basic("Island", "Island"))
	battlefieldCard(g, active, basic("Island", "Island"))
	advanceTo(t, g, game.StepPrecombatMain)
	giveEnergy(t, g, active, 3)

	acts := activationsOf(legal.EnumerateFor(g, active.ID), src)
	if len(acts) != 1 {
		t.Fatalf("want one activation, got %v", labels(acts))
	}
	if x := xValueOf(t, acts[0]); x != 3 {
		t.Errorf("%q is X=%d, want 3", acts[0].Label, x)
	}
	dispatchOne(t, g, active.ID, acts[0])
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == apparatus && c.Tapped {
			t.Error("the auto-tap tapped Conversion Apparatus")
		}
	}
}
