package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// S82 seam player-coolness-tally (#5458) — Rainbow Dash: "Whenever a
// creature you control with flying and/or haste attacks, you get 20%
// cooler. Sonic Rainboom — {T}: If you're at least 100% cool, add
// {W}{U}{B}{R}{G}, draw a card, and reset your coolness." (CR 508.3a,
// CR 605.1a, CR 122.1: coolness is not a counter.)

const rainbowDashOracle = "fe0b4822-7db2-4d74-ba31-8df495fbaeb1"

func TestRainbowDashIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(rainbowDashOracle)
	if !ok {
		t.Fatal("Rainbow Dash is not registered")
	}
	if spec.Name != "Rainbow Dash" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// Each attacker with flying or haste makes you 20% cooler; one with
// neither does not, and the coolness reaches the player's view.
func TestRainbowDashCoolnessGrowsPerFlyingOrHastyAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dash := effectstest.PushCatalogPermanent(g, me.ID, "Rainbow Dash", "Legendary Creature — Pegasus", rainbowDashOracle, false)
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird",
		TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
	bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
	g.WithWriteLock(func() {
		for _, id := range []game.TargetRef{{ID: flier}, {ID: bear}} {
			effectstest.FindBattlefieldCardByID(g, id.ID).SummonedThisTurn = false
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, dash, flier, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Coolness != 40 {
		t.Fatalf("after Rainbow Dash, a flier and a bear attacked: %d%% cool, want 40", me.Coolness)
	}
	if opp.Coolness != 0 {
		t.Errorf("the opponent got %d%% cooler", opp.Coolness)
	}
	if me.Counters["coolness"] != 0 {
		t.Error("coolness was written as a counter")
	}
	view := protocol.ViewOfGameFor(g, me.ID.String())
	found := false
	for _, s := range view.Seats {
		if s.ID == me.ID.String() {
			found = true
			if s.Coolness != 40 {
				t.Errorf("the view shows %d%% cool, want 40", s.Coolness)
			}
		}
	}
	if !found {
		t.Fatal("no view of my seat")
	}
}

// At 100% cool Sonic Rainboom adds the five colours, draws a card and
// resets coolness; below it adds nothing and draws nothing.
func TestRainbowDashSonicRainboomNeedsOneHundredPercent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dash := effectstest.PushCatalogPermanent(g, me.ID, "Rainbow Dash", "Legendary Creature — Pegasus", rainbowDashOracle, false)
	effectstest.AdvanceToMain(t, g)

	g.WithWriteLock(func() { g.AddCoolnessForEffect(me.ID, 80) })
	hand := me.Hand.Size()
	_ = g.ActivateManaAbility(me.ID, dash, 0, game.ManaAbilityParams{})
	if me.ManaPool.Total() != 0 || me.Hand.Size() != hand || me.Coolness != 80 {
		t.Fatalf("at 80%%: pool %d, hand %+d, coolness %d; want nothing", me.ManaPool.Total(), me.Hand.Size()-hand, me.Coolness)
	}

	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardByID(g, dash).Tapped = false
		g.AddCoolnessForEffect(me.ID, 40)
	})
	if err := g.ActivateManaAbility(me.ID, dash, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("Sonic Rainboom at 120%%: %v", err)
	}
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if got := effectstest.PoolCount(me, c); got != 1 {
			t.Errorf("{%s} in the pool: %d, want 1", c, got)
		}
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("drew %d, want 1", me.Hand.Size()-hand)
	}
	if me.Coolness != 0 {
		t.Errorf("coolness %d%% after the reset, want 0", me.Coolness)
	}
}
