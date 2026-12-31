package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_deploy_engine_test.go pins #10395 (emperor_deploy_engine.go):
// seed 61962301's emperor deployed its commander Sai, Master Thopterist
// to a general, then cast six artifact spells that made no Thopter.

// deploySai is a 1/4 whose triggered row fires on its controller's artifact
// casts, as the catalog declares Sai, Master Thopterist.
func deploySai(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Sai, Master Thopterist", 1, 4)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Thopter",
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, Fires: "you_cast", CastSpells: "artifact"}}}
	return c
}

// deployStormcatch is a 3/1 whose static row discounts its controller's
// instants and sorceries (Stormcatch Mentor).
func deployStormcatch(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Stormcatch Mentor", 3, 1)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Instant and sorcery spells you cast cost {1} less to cast.",
		Discounts: &protocol.SpellDiscountView{Amount: 1, TypeWords: "Instant Sorcery"}}}
	return c
}

// deployVeyran is a 2/2 that makes its controller's instant and sorcery
// triggers fire again (Veyran, Voice of Duality).
func deployVeyran(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Veyran, Voice of Duality", 2, 2)
	c.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	return c
}

func engineDeployOff() *heuristic.Policy {
	off := heuristic.DefaultConfig()
	off.HoldInstantRemoval = false
	off.EmperorDeployLasting = false
	return heuristic.NewWithConfig(off)
}

// Each engine stays home and the smaller plain body goes; with the switch
// off the engine goes, being the bigger.
func TestTheEmperorKeepsItsSpellEnginesHome(t *testing.T) {
	for _, engine := range []protocol.CardView{deploySai(cardID(1), 1), deployStormcatch(cardID(1), 1), deployVeyran(cardID(1), 1)} {
		engine.Power = 4
		bear := creature(cardID(2), 1, "Grizzly Bears", 2, 2)
		v := newView(emperorSeats(), withBattlefield(engine, bear), withTurn(9, 1, "precombat_main"))
		in := input(1, v, passMove(1),
			deployTo(t, 1, engine.InstanceID, engine.Name, 0),
			deployTo(t, 1, bear.InstanceID, "Grizzly Bears", 0))
		if got := chose(t, in, decide(t, emperorPolicy(true), in)); !strings.HasPrefix(got, "Deploy Grizzly Bears") {
			t.Errorf("%s: chose %q, want the Grizzly Bears deployed and the engine kept", engine.Name, got)
		}
		if got := chose(t, in, decide(t, engineDeployOff(), in)); !strings.HasPrefix(got, "Deploy "+engine.Name) {
			t.Errorf("%s: switch off chose %q, want the engine; the test no longer shows the difference", engine.Name, got)
		}
	}
}

// With only an engine to deploy, the emperor deploys nothing.
func TestTheEmperorDeploysNoLoneSpellEngine(t *testing.T) {
	engine := deploySai(cardID(1), 1)
	in := input(1, newView(emperorSeats(), withBattlefield(engine), withTurn(9, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, engine.InstanceID, engine.Name, 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); strings.HasPrefix(got, "Deploy") {
		t.Errorf("only Sai on offer: chose %q, want no deploy", got)
	}
}

// A creature whose triggered row fires on something else (a landfall
// payoff) is a body like any other, and it goes.
func TestTheEmperorDeploysAnotherTriggerCreature(t *testing.T) {
	baloths := creature(cardID(1), 1, "Rampaging Baloths", 6, 6)
	baloths.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a 4/4 Beast (landfall)", Landfall: true,
		Purpose: &protocol.PurposeView{Tokens: 1}}}
	in := input(1, newView(emperorSeats(), withBattlefield(baloths), withTurn(9, 1, "precombat_main")), passMove(1),
		deployTo(t, 1, baloths.InstanceID, "Rampaging Baloths", 0))
	if got := chose(t, in, decide(t, emperorPolicy(true), in)); !strings.HasPrefix(got, "Deploy Rampaging Baloths") {
		t.Errorf("chose %q, want Rampaging Baloths deployed", got)
	}
}
