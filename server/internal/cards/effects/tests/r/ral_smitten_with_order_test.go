package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const ralSmittenOracle = "8f8aefe6-3364-49c8-b559-1853c778a403"

func ralOnBoard(t *testing.T, g *game.Game, owner uuid.UUID, loyalty int) uuid.UUID {
	t.Helper()
	ral := effectstest.PushCatalogPermanent(g, owner, "Ral, Smitten with Order", "Legendary Planeswalker — Ral", ralSmittenOracle, false)
	effectstest.FindBattlefieldCardForTest(g, ral).Counters = map[string]int{game.CounterLoyalty: loyalty}
	return ral
}

// +1 on a Tomik: +1/+1 and double strike; on another creature only +1/+1.
func TestRalSmittenPlusOneGivesTomikDoubleStrike(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tomik bool
	}{{"Tomik, Distinguished Advokist", true}, {"Tomas the Bear", false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		ral := ralOnBoard(t, g, me.ID, 4)
		bear := effectstest.PushVanillaCreature(g, me.ID, tc.name, 2, 2)
		effectstest.B16Activate(t, g, me.ID, ral, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
		effectstest.PassPriorityAroundTable(t, g)
		if p := effectstest.CurrentPowerFor(t, g, bear); p != 3 {
			t.Errorf("%s: power %d, want 3", tc.name, p)
		}
		if got := effectstest.HasKeywordOnBattlefield(t, g, bear, "double strike"); got != tc.tomik {
			t.Errorf("%s: double strike = %v, want %v", tc.name, got, tc.tomik)
		}
	}
}

// −8: an instant in the graveyard can be cast for {1} by flashback, and
// as it is cast its granted storm copies it once for each spell cast
// before it this turn. A card that reaches the graveyard afterwards gains
// neither (CR 611.2c).
func TestRalSmittenMinusEightGrantsFlashbackOneAndStorm(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	for _, name := range []string{"Free Thought", "Free Idea"} {
		id := effectstest.HandSpell(me, name, "Instant", "{0}")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	old := effectstest.SeedGraveyardCard(t, g, "Old Spark", "Instant", "test-ral-old-spark")
	ral := ralOnBoard(t, g, me.ID, 8)
	effectstest.B16Activate(t, g, me.ID, ral, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	late := effectstest.SeedGraveyardCard(t, g, "Late Spark", "Instant", "test-ral-late-spark")
	if perm := effectstest.GrantedPermissionOn(g, me.ID, late, game.ZoneGraveyard); perm.Granted() {
		t.Fatal("a card that reached the graveyard afterwards gained flashback")
	}

	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, old, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Strict: true}); err != nil {
		t.Fatalf("cast Old Spark by flashback {1}: %v", err)
	}
	// The storm trigger is above the spell; resolving it makes the copies.
	for i := 0; i < 4 && len(effectstest.CopiesOnStack(g)) == 0 && g.Stack.Size() > 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if n := len(effectstest.CopiesOnStack(g)); n != 2 {
		t.Fatalf("storm made %d copies, want 2 (two spells were cast before it)", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Contains(old) {
		t.Error("a flashback spell is exiled as it leaves the stack")
	}
}
