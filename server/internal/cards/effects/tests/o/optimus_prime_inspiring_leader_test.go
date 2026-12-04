package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const cecilOracle = "e4719557-d94e-490f-8a56-c1867a01d2ef"

const optimusPrimeOracle = "9cf22aee-0f97-4bf6-8941-22c7e0dcafd7"

func TestOptimusPrimeRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(optimusPrimeOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registration: %+v", spec)
	}
}

func TestOptimusPrimeTurnsADoubleFacedPermanentOver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	prime := effectstest.PushCatalogPermanent(g, me.ID, "Optimus Prime, Inspiring Leader", "Legendary Artifact Creature — Autobot", optimusPrimeOracle, false)
	cecil := pushOptimusDFC(g, me.ID)
	target := []game.TargetRef{{Kind: game.TargetCard, ID: cecil}}
	if err := g.ActivateCatalogAbility(me.ID, prime, 0, game.ActivateAbilityParams{Strict: true, Targets: target}); err == nil {
		t.Error("activated without paying {1}")
	}
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, prime, 0, game.ActivateAbilityParams{Strict: true, Targets: target}); err != nil {
		t.Fatalf("activate on Cecil: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, cecil); c.ActiveFace != 1 {
		t.Errorf("Cecil face %d, want the back face", c.ActiveFace)
	}
	// A permanent with no other face is left alone.
	if err := g.ActivateCatalogAbility(me.ID, prime, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: prime}}}); err != nil {
		t.Fatalf("activate on itself: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, prime); c.ActiveFace != 0 {
		t.Errorf("single-faced Prime face %d, want 0", c.ActiveFace)
	}
	// An opponent's permanent is not a legal target.
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := pushOptimusDFC(g, foe.ID)
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, prime, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}); err == nil {
		t.Error("turned an opponent's permanent over")
	}
}

func TestOptimusPrimeBecomesASixSixConstructAndTeamGainsTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	prime := effectstest.PushCatalogPermanent(g, me.ID, "Optimus Prime, Inspiring Leader", "Legendary Artifact Creature — Autobot", optimusPrimeOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Grizzly Bears", "Creature — Bear", "", false)
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, prime, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, prime)
	if p := effectstest.EffectivePower(t, g, prime); p != 6 {
		t.Errorf("power %d, want 6", p)
	}
	if !c.HasSubtype("Construct") || c.HasSubtype("Autobot") || !c.IsArtifact() || !c.IsCreature() {
		t.Errorf("types %v subtypes %v, want Construct only", c.Effective().Types, c.Effective().Subtypes)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, prime, "trample") {
		t.Error("Prime lacks trample")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "trample") {
		t.Error("Bear lacks trample")
	}
}

// pushOptimusDFC puts a two-faced permanent (a transform card) onto the
// battlefield under owner's control, front face up.
func pushOptimusDFC(g *game.Game, owner uuid.UUID) uuid.UUID {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: cecilOracle, Layout: game.LayoutTransform,
		Owner: owner, Controller: owner,
		Faces: []game.Face{
			{Name: "Front Knight", TypeLine: "Creature — Human Knight", Power: 2, Toughness: 2},
			{Name: "Back Knight", TypeLine: "Creature — Dragon", Power: 4, Toughness: 4},
		},
	}
	c.SetFace(0)
	g.Battlefield.PushTop(c)
	return c.InstanceID
}
