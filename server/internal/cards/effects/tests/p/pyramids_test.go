package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pyramids_test.go — Pyramids (Arabian Nights, S82 second pass, #5641).

const pyramidsOracle = "da2f0d16-3cb4-492d-8535-52a31dbae95e"

func TestPyramidsIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(pyramidsOracle)
	if !ok {
		t.Fatal("Pyramids is not registered")
	}
	if spec.Name != "Pyramids" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func pyramidsAura(g *game.Game, owner, host uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Aura", TypeLine: "Enchantment — Aura", Owner: owner, Controller: owner,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host},
	})
}

// Mode one: "Destroy target Aura attached to a land." An Aura on a creature
// is not a legal target.
func TestPyramidsDestroysAnAuraOnALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	pyr := effectstest.PushCatalogPermanent(g, me.ID, "Pyramids", "Artifact", pyramidsOracle, false)
	land := effectstest.B12Permanent(g, opp.ID, "Swamp", "Basic Land — Swamp")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	onLand := pyramidsAura(g, opp.ID, land)
	onBear := pyramidsAura(g, opp.ID, bear)
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, pyr, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0}, Targets: effectstest.CardRefs(onBear)}); err == nil {
		t.Fatal("targeted an Aura on a creature")
	}
	effectstest.P7Activate(t, g, me, pyr, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0}, Targets: effectstest.CardRefs(onLand)})
	if g.Battlefield.Contains(onLand) || !g.Battlefield.Contains(onBear) {
		t.Errorf("land Aura present = %v, creature Aura present = %v; want gone and kept",
			g.Battlefield.Contains(onLand), g.Battlefield.Contains(onBear))
	}
}

// Mode two, the clause it was skipped for: the next destruction of the land
// this turn removes its marked damage instead (CR 614.1a, 120.6). It is not a
// regeneration: the land is not tapped, "can't be regenerated" does not stop
// it, and a second destruction destroys it.
func TestPyramidsSavesTheLandFromItsNextDestruction(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	pyr := effectstest.PushCatalogPermanent(g, me.ID, "Pyramids", "Artifact", pyramidsOracle, false)
	land := effectstest.B12Creature(g, me.ID, "Dryad Arbor", "Land Creature — Forest Dryad", 1, 3)
	if err := g.MarkDamage(land, 2); err != nil {
		t.Fatalf("MarkDamage: %v", err)
	}
	effectstest.B06AddMana(me, "C", "C")
	effectstest.P7Activate(t, g, me, pyr, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(land)})

	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(land, game.DestroyOptions{CantBeRegenerated: true}); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if !g.Battlefield.Contains(land) {
		t.Fatal("the land was destroyed")
	}
	if got := effectstest.DamageMarkedOn(g, land); got != 0 {
		t.Errorf("%d damage left on the land, want all removed", got)
	}
	if effectstest.LayeredCard(t, g, land).Tapped {
		t.Error("the land was tapped: Pyramids does not regenerate")
	}
	effectstest.DestroyIt(t, g, land)
	if g.Battlefield.Contains(land) {
		t.Error("a second destruction this turn did not destroy the land")
	}
}

// Mode two targets a land only, and the ability needs its {2}.
func TestPyramidsRefusesANonlandTargetAndAnEmptyPool(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	pyr := effectstest.PushCatalogPermanent(g, me.ID, "Pyramids", "Artifact", pyramidsOracle, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	if err := g.ActivateCatalogAbility(me.ID, pyr, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(land)}); err == nil {
		t.Fatal("activated with an empty pool")
	}
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, pyr, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("targeted a creature that is not a land")
	}
}
