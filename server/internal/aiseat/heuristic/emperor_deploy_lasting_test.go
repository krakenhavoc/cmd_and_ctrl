package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// emperor_deploy_lasting_test.go pins Config.EmperorDeployLasting
// (#10357, emperor_deploy_lasting.go): seed 19110001's emperor animated
// Raging Ravine and deployed it, handing its general a land for good.

// The emperor on seat 1 has Raging Ravine animated until end of turn
// (3/3) and a 2/2. It deploys the 2/2, never the land; with the switch
// off the land goes, being the bigger.
func TestTheEmperorKeepsItsAnimatedLand(t *testing.T) {
	ravine := creature(cardID(1), 1, "Raging Ravine", 3, 3)
	ravine.TypeLine = "Land Creature — Elemental"
	ravine.CreatureThisTurnOnly = true
	bear := creature(cardID(2), 1, "Grizzly Bears", 2, 2)
	v := newView(emperorSeats(), withBattlefield(ravine, bear), withTurn(9, 1, "precombat_main"))
	in := input(1, v, passMove(1),
		deployTo(t, 1, ravine.InstanceID, "Raging Ravine", 0),
		deployTo(t, 1, bear.InstanceID, "Grizzly Bears", 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); !strings.HasPrefix(got, "Deploy Grizzly Bears") {
		t.Errorf("chose %q, want the Grizzly Bears deployed and the Ravine kept", got)
	}
	off := heuristic.DefaultConfig()
	off.HoldInstantRemoval = false
	off.EmperorDeployLasting = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); !strings.HasPrefix(got, "Deploy Raging Ravine") {
		t.Errorf("switch off chose %q, want the Ravine; the test no longer shows the difference", got)
	}

	// With only the land to deploy, the emperor deploys nothing.
	in = input(1, newView(emperorSeats(), withBattlefield(ravine), withTurn(9, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, ravine.InstanceID, "Raging Ravine", 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); strings.HasPrefix(got, "Deploy") {
		t.Errorf("only the land on offer: chose %q, want no deploy", got)
	}
}

// A land that stays a creature (Nissa's +1: a 0/0 with three counters)
// is a lasting body, and it goes like any other creature.
func TestTheEmperorDeploysALastingLandCreature(t *testing.T) {
	forest := creature(cardID(1), 1, "Forest", 3, 3)
	forest.TypeLine = "Basic Land Creature — Forest Elemental"
	in := input(1, newView(emperorSeats(), withBattlefield(forest), withTurn(7, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, forest.InstanceID, "Forest", 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); !strings.HasPrefix(got, "Deploy Forest") {
		t.Errorf("chose %q, want the lasting 3/3 land creature deployed", got)
	}
}
