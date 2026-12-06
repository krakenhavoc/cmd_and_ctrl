package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f241_tax_test.go — GAP7 batch f241 (#6479): the five "highest
// commander tax among your commanders" cards, through the real catalog.

const (
	f241TaxBolt    = "885afcc2-9b4f-4dae-8690-8b5a04d1aa01"
	f241TaxDraw    = "e6262e8e-708c-4eab-84a2-154f65bde6fc"
	f241TaxHounds  = "11bf3559-cf49-4855-b6f5-31a2bfb03620"
	f241TaxKeeper  = "5544279d-362c-4eb2-a8bf-a8f9e766947e"
	f241TaxSweeper = "44e2c651-4881-40a7-9ffe-fb4af7a7643c"
)

func TestF241TaxCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f241TaxBolt: "Tax Bolt", f241TaxDraw: "Tax Draw", f241TaxHounds: "Tax Hounds",
		f241TaxKeeper: "Tax Keeper", f241TaxSweeper: "Tax Sweeper",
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

// f241Commanders seeds `me` with commanders cast the given numbers of times
// from the command zone (a commander in the command zone each).
func f241Commanders(g *game.Game, me *game.Player, casts ...int) {
	for _, n := range casts {
		c := game.NewCard("Test Commander", me.ID)
		c.TypeLine, c.IsCommander = "Legendary Creature — Human", true
		me.Command.PushTop(c)
		me.CommanderCasts[c.InstanceID] = n
	}
}

func TestF241HighestCommanderTaxIsTheLargestAmongYourCommanders(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	if got := effects.HighestCommanderTax(g, me.ID); got != 0 {
		t.Errorf("no commander: tax %d, want 0", got)
	}
	f241Commanders(g, me, 1, 3)
	f241Commanders(g, opp, 9)
	g.WithWriteLock(func() {
		if got := effects.HighestCommanderTax(g, me.ID); got != 6 {
			t.Errorf("casts 1 and 3: tax %d, want 6 (the opponent's commander is not mine)", got)
		}
	})
}

func TestF241TaxBoltDealsTheTaxToAnyTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	f241Commanders(g, me, 2)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Tax Bolt", "Instant", f241TaxBolt,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 4 {
		t.Errorf("damage %d, want 4 (cast twice: {4})", got)
	}
}

func TestF241TaxBoltWithNoCommanderDealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	_, opp := effectstest.SqActive(g)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Tax Bolt", "Instant", f241TaxBolt,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("life %d -> %d with no commander", life, opp.Life)
	}
}

func TestF241TaxDrawDrawsTheTax(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := effectstest.SqActive(g)
	f241Commanders(g, me, 1)
	effectstest.CastCatalogSpell(t, g, "Tax Draw", "Instant", f241TaxDraw, nil)
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
}

func TestF241TaxHoundsMakesDogsEqualToTheTax(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := effectstest.SqActive(g)
	f241Commanders(g, me, 2)
	effectstest.CastCatalogSpell(t, g, "Tax Hounds", "Sorcery", f241TaxHounds, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(effectstest.S46Tokens(g, me.ID, "Dog")); got != 4 {
		t.Errorf("%d Dogs, want 4", got)
	}
}

func TestF241TaxSweeperShrinksEveryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	f241Commanders(g, me, 1)
	small := effectstest.DcSeed(g, opp.ID, "Small", "Creature — Bear", "", 2, 2)
	big := effectstest.DcSeed(g, me.ID, "Big", "Creature — Bear", "", 4, 5)
	effectstest.CastCatalogSpell(t, g, "Tax Sweeper", "Sorcery", f241TaxSweeper, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the 2/2 survived -2/-2")
	}
	if !g.Battlefield.Contains(big) {
		t.Fatal("the 4/5 died to -2/-2")
	}
	if p, tt := effectstest.EffectivePTOf(t, g, big); p != 2 || tt != 3 {
		t.Errorf("the 4/5 is %d/%d, want 2/3", p, tt)
	}
}

func TestF241TaxKeeperGrowsWithTheTax(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	keeper := effectstest.PushCatalogPermanent(g, me.ID, "Tax Keeper", "Creature — Elf Advisor", f241TaxKeeper, false)
	read := func() (int, int) { return effectstest.EffectivePTOf(t, g, keeper) }
	if p, tt := read(); p != 1 || tt != 1 {
		t.Fatalf("with no commander: %d/%d, want 1/1", p, tt)
	}
	f241Commanders(g, me, 2)
	g.BumpLayerVersionForTest() // the cast path bumps it as the count rises
	if p, tt := read(); p != 5 || tt != 5 {
		t.Errorf("after two casts: %d/%d, want 5/5", p, tt)
	}
}
