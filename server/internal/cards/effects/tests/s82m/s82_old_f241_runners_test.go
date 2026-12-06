package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f241_runners_test.go — GAP7 batch f241 (#6479): the Runners, through
// the real catalog.

const (
	f241MillingRunner = "c3a63315-9fa7-4742-b8dd-f7cf91781c94"
	f241BearForce     = "cae2a057-95fe-46de-a479-a40c4b3a4b9d"
)

func TestF241RunnersAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f241MillingRunner: "The Milling Runner", f241BearForce: "The Bear Force Pilot Runner",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF241MillingRunnerMillsTheChosenPlayerOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	runner := effectstest.B12Push(g, me.ID, "The Milling Runner", "Legendary Creature — Cat Gamer", f241MillingRunner, 1, 2)
	lib := opp.Library.Size()
	effectstest.DeclareAttack(t, g, opp.ID, runner)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - opp.Library.Size(); got != 3 {
		t.Errorf("the opponent's library lost %d cards, want 3", got)
	}
}

func TestF241BearForcePilotRunnerMakesAVehicleThatCountsBears(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.DcSeed(g, me.ID, "Bear A", "Creature — Bear", "", 2, 2)
	effectstest.TrekB31Enter(t, g, me, game.Card{Name: "The Bear Force Pilot Runner", TypeLine: "Legendary Creature — Bear Pilot Gamer", OracleID: f241BearForce, Power: 2, Toughness: 2})
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.S46Tokens(g, me.ID, "Vehicle")
	if len(toks) != 1 {
		t.Fatalf("%d Vehicle tokens, want 1", len(toks))
	}
	c := effectstest.BattlefieldCardCopy(t, g, toks[0].InstanceID)
	if !c.HasSubtype("Vehicle") || !c.IsArtifact() {
		t.Errorf("token is %q, want an artifact Vehicle", c.TypeLine)
	}
	// Two Bears (the Runner and Bear A): the Vehicle is 0/0 + 2.
	if p, tt := effectstest.EffectivePTOf(t, g, toks[0].InstanceID); p != 2 || tt != 2 {
		t.Errorf("Vehicle is %d/%d, want 2/2 (two Bears)", p, tt)
	}
}
