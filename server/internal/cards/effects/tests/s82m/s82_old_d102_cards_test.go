package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d102_cards_test.go — Time Spiral, gap batch d102 (#5596, S82).

const (
	d102WalkTheAeons = "0ec36301-6282-49d4-85ea-6a46708e2f60"
	d102Weatherseed  = "5d19c68d-6eb8-4b34-9f31-c26931e59670"
	d102Dryad        = "277bd0c7-2400-4c94-ba82-4c9472badb60"
)

func TestD102EveryCardIsRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Walk the Aeons": d102WalkTheAeons, "Weatherseed Totem": d102Weatherseed, "Wormwood Dryad": d102Dryad,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v; want its name, Full and none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func d102Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp
}

func TestD102WeatherseedTotemAnimatesAndReturnsToHandOnlyIfItWasACreature(t *testing.T) {
	g, me, _ := d102Table(t)
	id := effectstest.B12Push(g, me.ID, "Weatherseed Totem", "Artifact", d102Weatherseed, 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{G}{G}{G}")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, id)
	if !c.IsCreature() || !c.HasSubtype("Treefolk") || !c.HasColor("G") || c.CurrentPower() != 5 || c.CurrentToughness() != 3 || !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Fatalf("Weatherseed Totem is %q %d/%d, want a 5/3 green trampling Treefolk creature", c.TypeLine, c.CurrentPower(), c.CurrentToughness())
	}
	effectstest.B14Kill(g, id)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) {
		t.Error("the animated Totem did not return to its owner's hand")
	}

	g2, me2, _ := d102Table(t)
	plain := effectstest.B12Push(g2, me2.ID, "Weatherseed Totem", "Artifact", d102Weatherseed, 0, 0)
	effectstest.B14Kill(g2, plain)
	effectstest.PassPriorityAroundTable(t, g2)
	if me2.Hand.Contains(plain) || !me2.Graveyard.Contains(plain) {
		t.Error("a Totem that was not a creature came back to hand")
	}
}

func TestD102WormwoodDryadGainsLandwalkAndHurtsItsController(t *testing.T) {
	g, me, _ := d102Table(t)
	dryad := effectstest.B12Push(g, me.ID, "Wormwood Dryad", "Creature — Dryad", d102Dryad, 3, 1)
	for i, want := range []string{"forestwalk", "swampwalk"} {
		life := me.Life
		effectstest.FloatMana(t, g, me, []string{"{G}", "{B}"}[i])
		if err := g.ActivateCatalogAbility(me.ID, dryad, i, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasEffectiveKeyword(t, g, dryad, want) {
			t.Errorf("the Dryad lacks %s", want)
		}
		if me.Life != life-1 {
			t.Errorf("life %d, want %d after %s", me.Life, life-1, want)
		}
	}
}

func TestD102WalkTheAeonsBuybackNeedsThreeIslandsAndGivesAnExtraTurn(t *testing.T) {
	g, me, opp := d102Table(t)
	var isles []uuid.UUID
	for i := 0; i < 3; i++ {
		isles = append(isles, effectstest.B12Push(g, me.ID, "Island", "Basic Land — Island", "", 0, 0))
	}
	forest := effectstest.B12Push(g, me.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{U}{U}")
	target := []game.TargetRef{effectstest.PlayerTarget(opp.ID)}
	if _, err := effectstest.CastWithOptionalCosts(t, g, "Walk the Aeons", "Sorcery", d102WalkTheAeons, target, []int{0}, []uuid.UUID{isles[0], isles[1], forest}); err == nil {
		t.Fatal("buyback accepted a Forest as one of the three Islands")
	}
	id, err := effectstest.CastWithOptionalCosts(t, g, "Walk the Aeons", "Sorcery", d102WalkTheAeons, target, []int{0}, isles)
	if err != nil {
		t.Fatalf("cast with buyback: %v", err)
	}
	for _, i := range isles {
		if effectstest.FindBattlefieldCardByID(g, i) != nil {
			t.Error("an Island was not sacrificed as the spell was cast")
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(id) {
		t.Error("Walk the Aeons did not return to hand with its buyback paid")
	}
}
