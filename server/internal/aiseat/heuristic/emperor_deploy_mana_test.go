package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_deploy_mana_test.go pins #10438 (emperor_deploy_mana.go): seed
// 20220102's emperor deployed Llanowar Elves in round 2, on one land with
// seven cards in hand, and cast nothing that turn.

// deployElves is a 1/1 with its own {T}: Add {G}.
func deployElves(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Llanowar Elves", 1, 1)
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Label: "Add {G}", TapCost: true, Produced: "{G}"}}
	return c
}

func manaDeployOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.HoldInstantRemoval = false
	off.EmperorDeployLasting = false
	return heuristic.NewWithConfig(off)
}

// The Elves stay home and nothing goes; with the switch off they go.
func TestTheEmperorKeepsItsManaCreatureHome(t *testing.T) {
	elves := deployElves(cardID(1), 1)
	in := input(1, newView(emperorSeats(), withBattlefield(elves), withTurn(8, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, elves.InstanceID, elves.Name, 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); strings.HasPrefix(got, "Deploy") {
		t.Errorf("only the Elves on offer: chose %q, want no deploy", got)
	}
	if got := chose(t, in, decide(t, manaDeployOff(), in)); !strings.HasPrefix(got, "Deploy Llanowar Elves") {
		t.Errorf("switch off chose %q, want the Elves deployed; the test no longer shows the difference", got)
	}
}

// Beside a plain body, the body goes, even the smaller one; a creature
// whose only mana ability is granted is a body like any other.
func TestTheEmperorDeploysTheBodyBesideItsManaCreature(t *testing.T) {
	myr := deployElves(cardID(1), 1)
	myr.Name, myr.Power, myr.Toughness = "Palladium Myr", 2, 2
	bird := creature(cardID(2), 1, "Bird", 1, 1)
	in := input(1, newView(emperorSeats(), withBattlefield(myr, bird), withTurn(9, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, myr.InstanceID, myr.Name, 0),
		deployTo(t, 1, bird.InstanceID, bird.Name, 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); !strings.HasPrefix(got, "Deploy Bird") {
		t.Errorf("chose %q, want the Bird deployed and the Myr kept", got)
	}
	granted := deployElves(cardID(3), 1)
	granted.Name, granted.Power = "Grizzly Bears", 2
	granted.ManaAbilities[0].GrantedBy = &protocol.GrantedByView{}
	in = input(1, newView(emperorSeats(), withBattlefield(granted), withTurn(9, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, granted.InstanceID, granted.Name, 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); !strings.HasPrefix(got, "Deploy Grizzly Bears") {
		t.Errorf("granted mana ability: chose %q, want the Bears deployed", got)
	}
}

// Seed 20220202: Nissa, Who Shakes the World's +1 made the emperor's
// Breeding Pool a 3/3 for good, and the emperor deployed it, giving its
// general one of its four lands. It did that six times in five rounds.
func TestTheEmperorKeepsItsAnimatedLandHome(t *testing.T) {
	pool := creature(cardID(1), 1, "Breeding Pool", 3, 3, keywords("vigilance", "haste"))
	pool.TypeLine = "Land Creature — Forest Island Elemental"
	pool.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "land:G", Label: "Add {G}", TapCost: true, Produced: "{G}"}}
	in := input(1, newView(emperorSeats(), withBattlefield(pool), withTurn(8, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, pool.InstanceID, pool.Name, 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); strings.HasPrefix(got, "Deploy") {
		t.Errorf("chose %q, want the land kept home", got)
	}
}
