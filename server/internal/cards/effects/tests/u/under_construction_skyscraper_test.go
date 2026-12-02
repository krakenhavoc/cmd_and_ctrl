package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const skyscraperOracle = "b8d7a2fb-ffc7-4f1f-8121-a7cc6b5e8fcb"

func TestUnderConstructionSkyscraperIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(skyscraperOracle)
	if !ok {
		t.Fatal("Under-Construction Skyscraper is not registered")
	}
	if spec.Name != "Under-Construction Skyscraper" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func skyscraperRows(t *testing.T, g *game.Game, id uuid.UUID) (own, granted int) {
	t.Helper()
	rows, origins := game.ManaAbilitiesWithOrigins(effectstest.GaLayered(t, g, id))
	for _, o := range origins {
		if o.Granted() {
			granted++
		}
	}
	return len(rows) - granted, granted
}

// Level 0: only "{T}: Add {C}". Level up {1} at sorcery speed puts a level
// counter on it; level 1 grants the four-colour ability.
func TestUnderConstructionSkyscraperLevelsUpIntoItsBands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	sky := effectstest.PushCatalogPermanent(g, me.ID, "Under-Construction Skyscraper", "Land", skyscraperOracle, false)
	if own, granted := skyscraperRows(t, g, sky); own != 1 || granted != 0 {
		t.Fatalf("level 0: %d own and %d granted mana rows, want 1 and 0", own, granted)
	}
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, sky, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("level up: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, sky)
	if c.Counters[game.CounterLevel] != 1 {
		t.Fatalf("level counters %d, want 1", c.Counters[game.CounterLevel])
	}
	if own, granted := skyscraperRows(t, g, sky); own != 1 || granted != 1 {
		t.Fatalf("level 1: %d own and %d granted mana rows, want 1 and 1", own, granted)
	}
	if err := effectstest.TapGrantedMana(t, g, me.ID, sky, "B"); err != nil {
		t.Fatalf("tap for B at level 1: %v", err)
	}
	if pool := effectstest.PoolColours(me); pool["B"] != 1 {
		t.Errorf("pool %v, want {B}", pool)
	}
	if effectstest.ScryChoiceFor(g, me.ID) != nil {
		t.Error("the level 1-7 ability scried")
	}
	// No band has a power/toughness box: nothing sets a size an animated
	// Skyscraper would wear.
	spec, _ := effects.Lookup(skyscraperOracle)
	for _, st := range spec.Static {
		if st.Layer == game.Layer7PT {
			t.Errorf("a band sets power and toughness: %q", st.Label)
		}
	}
}

// LEVEL 8+: the colour, then "Scry 1" as the mana is added, with no stack
// object.
func TestUnderConstructionSkyscraperScriesAtLevelEight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	sky := effectstest.PushCatalogPermanent(g, me.ID, "Under-Construction Skyscraper", "Land", skyscraperOracle, false)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(sky, game.CounterLevel, 8) })
	effectstest.SeedLibrary(me, "Top", "Second")
	if own, granted := skyscraperRows(t, g, sky); own != 1 || granted != 1 {
		t.Fatalf("level 8: %d own and %d granted mana rows, want 1 and 1", own, granted)
	}
	if err := effectstest.TapGrantedMana(t, g, me.ID, sky, "G"); err != nil {
		t.Fatalf("tap for G at level 8: %v", err)
	}
	if pool := effectstest.PoolColours(me); pool["G"] != 1 {
		t.Errorf("pool %v, want {G}", pool)
	}
	if g.Stack.Size() != 0 {
		t.Error("a mana ability used the stack")
	}
	ch := effectstest.ScryChoiceFor(g, me.ID)
	if ch == nil || len(ch.ScryCards) != 1 {
		t.Fatalf("no scry 1 prompt after tapping at level 8: %+v", ch)
	}
	if err := g.ResolveScry(ch.ID, me.ID, ch.ScryCards, nil); err != nil {
		t.Fatalf("ResolveScry: %v", err)
	}
	if got := effectstest.LibraryTopNames(me, 1); got[0] != "Second" {
		t.Errorf("top %q, want Second after bottoming Top", got[0])
	}
}
