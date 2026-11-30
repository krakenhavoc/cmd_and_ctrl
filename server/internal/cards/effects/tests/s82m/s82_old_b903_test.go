package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b903_test.go — Limited Edition Alpha, pump and combat tricks, batch
// 903 (#5642, S82 OLD). Every test plays the real catalog entry.

const (
	o903WallOfWater = "608cc65c-f99a-4ca3-be24-190d2556b411"
	o903SedgeTroll  = "a6a43190-cca2-4f07-afe9-8af681d777da"
	o903Gauntlet    = "d38ad188-515e-4865-a0ed-5d0fd4c7b453"
	o903Gargoyle    = "ef5248d4-4cd1-447c-bdcc-78a09a67d923"
	o903Castle      = "f3179c3c-7e53-44d2-b579-b9e677efe9d9"
	o903FrozenShade = "f75f9006-217d-4ec8-9c35-ceefe1c5ae4e"
)

func TestS82OldB903RegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o903WallOfWater: "Wall of Water", o903SedgeTroll: "Sedge Troll", o903Gauntlet: "Gauntlet of Might",
		o903Gargoyle: "Granite Gargoyle", o903Castle: "Castle", o903FrozenShade: "Frozen Shade",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func o903Table(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat]
}

func o903WantPT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	if gp, gt := effectstest.EffectivePTOf(t, g, id); gp != p || gt != tough {
		t.Errorf("power/toughness = %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

func TestS82OldB903DefenderWallCantAttackAndPumps(t *testing.T) {
	g, me := o903Table(t)
	wall := effectstest.B12Push(g, me.ID, "Wall of Water", "Creature — Wall", o903WallOfWater, 0, 5)
	if !effectstest.HasKeywordOnBattlefield(t, g, wall, "defender") {
		t.Error("Wall of Water lacks defender")
	}
	o903WantPT(t, g, wall, 0, 5)
	effectstest.B06AddMana(me, "U")
	if err := g.ActivateCatalogAbility(me.ID, wall, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	o903WantPT(t, g, wall, 1, 5)
	if err := g.ActivateCatalogAbility(me.ID, wall, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with no mana")
	}
}

func TestS82OldB903FrozenShadePumpsOneOneForEachB(t *testing.T) {
	g, me := o903Table(t)
	shade := effectstest.B12Push(g, me.ID, "Frozen Shade", "Creature — Shade", o903FrozenShade, 0, 1)
	for i := 0; i < 2; i++ {
		effectstest.B06AddMana(me, "B")
		if err := g.ActivateCatalogAbility(me.ID, shade, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	o903WantPT(t, g, shade, 2, 3)
}

func TestS82OldB903GraniteGargoylePumpsToughnessForR(t *testing.T) {
	g, me := o903Table(t)
	gar := effectstest.B12Push(g, me.ID, "Granite Gargoyle", "Creature — Gargoyle", o903Gargoyle, 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, gar, "flying") {
		t.Error("Granite Gargoyle lacks flying")
	}
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, gar, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	o903WantPT(t, g, gar, 2, 3)
}

func TestS82OldB903SedgeTrollGrowsWithYourSwampAndRegeneratesForB(t *testing.T) {
	g, me := o903Table(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	troll := effectstest.B12Push(g, me.ID, "Sedge Troll", "Creature — Troll", o903SedgeTroll, 2, 2)
	effectstest.B12Permanent(g, opp.ID, "Their Swamp", "Basic Land — Swamp")
	o903WantPT(t, g, troll, 2, 2)
	effectstest.B12Permanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	o903WantPT(t, g, troll, 3, 3)

	effectstest.B06AddMana(me, "B")
	if err := g.ActivateCatalogAbility(me.ID, troll, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.UsgB3Destroy(t, g, troll)
	if !g.Battlefield.Contains(troll) {
		t.Error("the regenerated Troll was destroyed")
	}
}

func TestS82OldB903CastleGivesUntappedCreaturesYouControlTwoToughness(t *testing.T) {
	g, me := o903Table(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Castle", "Enchantment", o903Castle, false)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	o903WantPT(t, g, mine, 2, 4)
	o903WantPT(t, g, theirs, 2, 2)
	if err := g.TapCard(mine, true); err != nil {
		t.Fatal(err)
	}
	o903WantPT(t, g, mine, 2, 2)
}

func TestS82OldB903GauntletOfMightPumpsRedCreaturesAndDoublesMountains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	redMine := effectstest.B31Push(g, me.ID, "Goblin Guide", "Creature — Goblin Scout", "", "{R}", 2, 2, "R")
	greenMine := effectstest.B31Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", "{1}{G}", 2, 2, "G")
	redTheirs := effectstest.B31Push(g, them.ID, "Raging Goblin", "Creature — Goblin Berserker", "", "{R}", 1, 1, "R")
	effectstest.PushCatalogPermanent(g, me.ID, "Gauntlet of Might", "Artifact", o903Gauntlet, false)
	o903WantPT(t, g, redMine, 3, 3)
	o903WantPT(t, g, redTheirs, 2, 2)
	o903WantPT(t, g, greenMine, 2, 2)

	mountain := effectstest.B31Push(g, me.ID, "Mountain", "Basic Land — Mountain", "", "", 0, 0)
	effectstest.TapForMana(t, g, me.ID, mountain)
	if got := effectstest.SortedPool(me); len(got) != 2 || got[0] != "R" || got[1] != "R" {
		t.Errorf("your pool = %v, want two red", got)
	}
	// An opponent's Mountain doubles for its controller.
	theirMountain := effectstest.B31Push(g, them.ID, "Mountain", "Basic Land — Mountain", "", "", 0, 0)
	effectstest.TapForMana(t, g, them.ID, theirMountain)
	if got := effectstest.SortedPool(them); len(got) != 2 || got[0] != "R" || got[1] != "R" {
		t.Errorf("their pool = %v, want two red", got)
	}
	// A Forest adds nothing extra.
	forest := effectstest.B31Push(g, me.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.TapForMana(t, g, me.ID, forest)
	if got := effectstest.SortedPool(me); len(got) != 1 || got[0] != "G" {
		t.Errorf("pool after a Forest = %v, want just {G}", got)
	}
}
