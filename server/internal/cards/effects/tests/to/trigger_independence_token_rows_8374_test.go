package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_token_rows_8374_test.go — #8374: the token rows
// built with effects.B34CreateTokens (Sporemound, Sharding Sphinx,
// Overlord of the Mistmoors, Thranduil, Mavren Fein, Down in the Valley)
// were closures, so they declared no footprint and every batch they were
// in asked. B34CreateTokens is now an effects.Do of the CreateToken
// primitive, which declares its footprint as every other token row does.

func TestB34TokenRowsDeclareAFootprint(t *testing.T) {
	for _, name := range []string{"Sporemound", "Thranduil, Sindarin Liege"} {
		o := effectstest.OracleByName(name)
		if o == "" {
			t.Fatalf("no catalog row for %s", name)
		}
		found := false
		for _, r := range game.CatalogTriggers(o) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintCreateToken && s.N >= 1 {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares a create-token footprint", name)
		}
	}
}

// The arena's batch (seed 64640801, turns 7–8): Sporemound's Saproling
// beside Rampaging Baloths' Beast on one land. Both only make a public
// token: a Saproling and a Beast in either order, no prompt.
func TestSporemoundBesideBalothsDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pushByName(t, g, me, "Sporemound", "Creature — Fungus")
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	orders, _ := settleSayingYes(t, g)
	if orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if got := effectstest.CountOnBattlefield(g, "Saproling", me.ID); got != 1 {
		t.Errorf("%d Saprolings, want 1", got)
	}
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 1 {
		t.Errorf("%d Beasts, want 1", got)
	}
}

// Beside Tatyova's gain and draw: the draw is mandatory and hidden, and
// nothing else in the batch decides anything, so the order can't matter.
func TestSporemoundBesideTatyovaDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pushByName(t, g, me, "Sporemound", "Creature — Fungus")
	pushByName(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	effectstest.ToMain(t, g)
	life, hand := me.Life, len(me.Hand.Cards)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if me.Life != life+1 || len(me.Hand.Cards) != hand+1 {
		t.Errorf("life %d → %d, hand %d → %d, want +1 and +1", life, me.Life, hand, len(me.Hand.Cards))
	}
}

// The order still shows where it can: under Cathars' Crusade, the token
// that enters first gets a counter from both Crusade triggers.
func TestSporemoundBesideBalothsUnderCatharsCrusadeStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pushByName(t, g, me, "Sporemound", "Creature — Fungus")
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders == 0 {
		t.Error("Sporemound beside Baloths under Cathars' Crusade did not ask")
	}
}
