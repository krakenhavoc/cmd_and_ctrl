package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f224_test.go — the schemes of GAP7 batch f224 (Archenemy: Nicol
// Bolas; seam S7-19, ADR 0231, #6479). Each test plays the real entry: the
// archenemy's precombat main phase begins and the top scheme is set in motion
// (CR 904.9); its abilities work from the command zone.

var (
	f224World = effectstest.SchemeFixture{Oracle: "15d9d687-f353-4f30-981c-677485a57367", Name: "This World Belongs to Me"}
	f224Yours = effectstest.SchemeFixture{Oracle: "01c08e2c-6169-43bf-8388-32ef37f253c9", Name: "What's Yours Is Now Mine"}
)

func TestF224SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f224World, f224Yours} {
		spec, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if spec.Name != fx.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", fx.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f224Settle(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func f224Opponents(g *game.Game, arch *game.Player) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p.ID != arch.ID {
			out = append(out, p)
		}
	}
	return out
}

// --- This World Belongs to Me --------------------------------------------

func TestF224ThisWorldBelongsToMeDrawsTwoAndAllowsASecondLand(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f224World)
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f224Settle(t, g)
	if got := arch.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
	first := effectstest.LpHandLand(arch, "Forest")
	second := effectstest.LpHandLand(arch, "Island")
	third := effectstest.LpHandLand(arch, "Swamp")
	if err := effectstest.LpPlay(t, g, arch, first); err != nil {
		t.Fatalf("the first land: %v", err)
	}
	if err := effectstest.LpPlay(t, g, arch, second); err != nil {
		t.Fatalf("the additional land was refused: %v", err)
	}
	if err := effectstest.LpPlay(t, g, arch, third); err == nil {
		t.Error("a third land was played in one turn")
	}
}

func TestF224ThisWorldBelongsToMeExtraLandIsForTheTurnOnly(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f224World)
	effectstest.AdvanceToMain(t, g)
	f224Settle(t, g)
	effectstest.AdvanceToDeclareAttackersOf(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToDeclareAttackersOf(t, g, arch.Seat)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	first := effectstest.LpHandLand(arch, "Forest")
	second := effectstest.LpHandLand(arch, "Island")
	if err := effectstest.LpPlay(t, g, arch, first); err != nil {
		t.Fatalf("the first land: %v", err)
	}
	if err := effectstest.LpPlay(t, g, arch, second); err == nil {
		t.Error("the additional land play carried over to the next turn")
	}
}

// --- What's Yours Is Now Mine --------------------------------------------

func TestF224WhatsYoursIsNowMineTakesAndUntapsForGood(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f224Yours)
	opp := f224Opponents(g, arch)[0]
	bear := effectstest.SeedBear(g, opp.ID)
	other := effectstest.SeedBear(g, f224Opponents(g, arch)[1].ID)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.LatestPickTarget(g, arch.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	mineOffered := false
	for _, id := range pick.PickTargetCards {
		if id == bear || id == other {
			mineOffered = true
		}
	}
	if !mineOffered {
		t.Error("an opponent's creature was not offered")
	}
	if err := g.ResolvePickTargets(pick.ID, arch.ID, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	f224Settle(t, g)
	check := func(when string) {
		t.Helper()
		var c game.Card
		var ok bool
		g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked(); c, ok = g.LookupCardForEffect(bear) })
		if !ok || c.Controller != arch.ID || c.Owner != opp.ID {
			t.Fatalf("%s: controller %v owner %v, want the archenemy to control it", when, c.Controller, c.Owner)
		}
	}
	check("on resolution")
	var tapped bool
	g.WithWriteLock(func() { c, _ := g.LookupCardForEffect(bear); tapped = c.Tapped })
	if tapped {
		t.Error("the creature was not untapped")
	}
	if c, _ := g.LookupCardForEffect(other); c.Controller == arch.ID {
		t.Error("an untargeted creature was taken")
	}
	// No duration: it is still the archenemy's after a full turn cycle.
	effectstest.AdvanceToDeclareAttackersOf(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToDeclareAttackersOf(t, g, arch.Seat)
	check("a turn later")
}

func TestF224WhatsYoursIsNowMineOnlyOpponentsCreaturesAreTargets(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f224Yours)
	mine := effectstest.SeedBear(g, arch.ID)
	theirs := effectstest.SeedBear(g, f224Opponents(g, arch)[0].ID)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.LatestPickTarget(g, arch.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	for _, id := range pick.PickTargetCards {
		if id == mine {
			t.Error("the archenemy's own creature was offered")
		}
	}
	found := false
	for _, id := range pick.PickTargetCards {
		found = found || id == theirs
	}
	if !found {
		t.Error("an opponent's creature was not offered")
	}
}
