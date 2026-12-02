package testsds

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const elementalResonanceOracle = "1f4ff059-e505-4746-ba4f-6b78a502f523"

func TestElementalResonanceManaForCost(t *testing.T) {
	for _, tc := range []struct {
		cost    string
		colored string
		generic int
	}{
		{"", "", 0},
		{"{2}{G}{W}", "{G}{W}", 2},
		{"{X}{R}", "{R}", 0},
		{"{W/U}{W/U}", "{W|U}{W|U}", 0},
		{"{2/W}{2/W}", "{W}{W}", 0},
		{"{B/P}{1}", "{B}", 1},
		{"{G/W/P}", "{G|W}", 0},
		{"{C}{C/R}", "{C|R}", 1},
		{"{S}", "", 0},
		{"{1000000}", "", 1000000},
	} {
		colored, generic := effects.OldD070ManaForCost(tc.cost)
		if colored != tc.colored || generic != tc.generic {
			t.Errorf("%q: got (%q, %d), want (%q, %d)", tc.cost, colored, generic, tc.colored, tc.generic)
		}
	}
}

// resonanceTable puts an Elemental Resonance of `owner` on `host`.
func resonanceTable(t *testing.T, g *game.Game, owner, host uuid.UUID) {
	t.Helper()
	aura := effectstest.B12Push(g, owner, "Elemental Resonance", "Enchantment — Aura", elementalResonanceOracle, 0, 0)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, aura); c != nil {
			c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
		}
	})
}

func beginMain(t *testing.T, g *game.Game, who uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBeginPrecombatMain, Actor: who}) })
	effectstest.PassPriorityAroundTable(t, g)
}

func TestElementalResonanceAddsTheEnchantedPermanentsManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	host := effectstest.B31Push(g, me.ID, "Host", "Creature — Test", "", "{2}{G}{W}", 2, 2, "G", "W")
	resonanceTable(t, g, me.ID, host)
	beginMain(t, g, me.ID)
	if got, want := effectstest.SortedPool(me), []string{"C", "C", "G", "W"}; !slices.Equal(got, want) {
		t.Errorf("pool %v, want %v", got, want)
	}
}

func TestElementalResonanceAHybridSymbolIsAPick(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	host := effectstest.B31Push(g, me.ID, "Host", "Creature — Test", "", "{W/U}", 1, 1, "W", "U")
	resonanceTable(t, g, me.ID, host)
	beginMain(t, g, me.ID)
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil {
		t.Fatal("no mana pick for the hybrid symbol")
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "U"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if got, want := effectstest.SortedPool(me), []string{"U"}; !slices.Equal(got, want) {
		t.Errorf("pool %v, want %v", got, want)
	}
}

// The Aura's controller adds the mana, not the enchanted permanent's, and only
// at the beginning of their own first main phase.
func TestElementalResonanceIsForItsControllerOnTheirOwnMainPhase(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B31Push(g, opp.ID, "Their Host", "Creature — Test", "", "{R}{R}", 2, 2, "R")
	resonanceTable(t, g, me.ID, host)
	beginMain(t, g, opp.ID)
	if len(effectstest.PoolColors(me)) != 0 || len(effectstest.PoolColors(opp)) != 0 {
		t.Errorf("mana was added on another player's main phase: %v %v", effectstest.PoolColors(me), effectstest.PoolColors(opp))
	}
	beginMain(t, g, me.ID)
	if got, want := effectstest.SortedPool(me), []string{"R", "R"}; !slices.Equal(got, want) {
		t.Errorf("pool %v, want %v: the Aura's controller adds the host's cost", got, want)
	}
	if len(effectstest.PoolColors(opp)) != 0 {
		t.Error("the enchanted permanent's controller got mana")
	}
}

// A land has no mana cost: nothing is added.
func TestElementalResonanceOnALandAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	resonanceTable(t, g, me.ID, land)
	beginMain(t, g, me.ID)
	if len(effectstest.PoolColors(me)) != 0 {
		t.Errorf("a land gave %v", effectstest.PoolColors(me))
	}
}
