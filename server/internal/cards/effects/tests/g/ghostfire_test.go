package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ghostfire_test.go — Ghostfire (#5594): "Ghostfire is colorless." is a CDA
// (CR 604.3) that holds in every zone, and the spell deals 3 damage to any
// target.

const ghostfireOracle = "3479a4e6-c67d-4958-8a47-43d3a2f69bb1"

func ghostfireCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Ghostfire", TypeLine: "Instant",
		OracleID: ghostfireOracle, ManaCost: "{2}{R}", Owner: owner, Controller: owner}
}

func TestGhostfireIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(ghostfireOracle)
	if !ok {
		t.Fatal("Ghostfire is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

func TestGhostfireIsColorlessInEveryZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	c := ghostfireCard(me.ID)
	if !c.IsColorless() || c.HasColor("R") {
		t.Fatalf("Ghostfire in hand reads as %v, want colourless", c.EffectiveColors())
	}
	effectstest.AdvanceToMain(t, g)
	me.Hand.PushTop(c)
	in, _ := g.LookupCardForEffect(c.InstanceID)
	if !in.IsColorless() {
		t.Fatalf("Ghostfire in hand reads as %v, want colourless", in.EffectiveColors())
	}
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	onStack, ok := g.LookupCardForEffect(c.InstanceID)
	if !ok || !onStack.IsColorless() {
		t.Errorf("Ghostfire on the stack reads as %v, want colourless", onStack.EffectiveColors())
	}
	effectstest.PassPriorityAroundTable(t, g)
	gy, ok := g.LookupCardForEffect(c.InstanceID)
	if !ok || !gy.IsColorless() {
		t.Errorf("Ghostfire in the graveyard reads as %v, want colourless", gy.EffectiveColors())
	}
}

func TestGhostfireDealsThreeToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := opp.Life
	effectstest.AdvanceToMain(t, g)
	c := ghostfireCard(me.ID)
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d life, want %d", opp.Life, life-3)
	}
}

// A creature with protection from red can be targeted and is dealt the
// damage: Ghostfire is a colourless source (CR 702.16b, 702.16e).
func TestGhostfireGetsPastProtectionFromRed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	knight := effectstest.Pr7bCreature(g, opp.ID, "Red Ward Knight", 4, "{1}{W}", []string{"W"}, "protection from red")
	effectstest.AdvanceToMain(t, g)
	c := ghostfireCard(me.ID)
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: knight}},
	}); err != nil {
		t.Fatalf("CastSpell at a protection-from-red creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if got := effectstest.FindCardAnywhere(t, g, knight).DamageMarked; got != 3 {
		t.Errorf("the protection-from-red knight has %d damage, want 3", got)
	}
}
