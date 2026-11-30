package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autumn_willow_test.go — S82 seam per-player-shroud-waiver (#5458, #5635).

const autumnWillowOracle = "c8c868f8-19a5-4cc5-b769-aa382f7b97ad"

func TestAutumnWillowIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(autumnWillowOracle)
	if !ok {
		t.Fatal("Autumn Willow is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

func autumnWillowActivate(t *testing.T, g *game.Game, who *game.Player, willow, player uuid.UUID) error {
	t.Helper()
	effectstest.FloatForTest(g, who, "G")
	return g.ActivateCatalogAbility(who.ID, willow, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: player}},
	})
}

// CR 702.18a: the Willow has shroud, so a Bolt cannot target it; once its
// ability names you, your Bolt can.
func TestAutumnWillowWaivesShroudForTheTargetPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	willow := effectstest.B12Push(g, me.ID, "Autumn Willow", "Legendary Creature — Avatar", autumnWillowOracle, 4, 4)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(willow)); err == nil {
		t.Fatal("a Bolt targeted a creature with shroud")
	}
	if err := autumnWillowActivate(t, g, me, willow, me.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(willow)); err != nil {
		t.Fatalf("the named player's Bolt could not target the Willow: %v", err)
	}
	if !effectstest.HasKeywordOf(g, willow, "shroud") {
		t.Error("the Willow lost shroud; the waiver is not a layer effect")
	}
}

// The waiver is for the target player only: naming an opponent leaves
// your own spells refused.
func TestAutumnWillowWaiverIsForThatPlayerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	willow := effectstest.B12Push(g, me.ID, "Autumn Willow", "Legendary Creature — Avatar", autumnWillowOracle, 4, 4)
	if err := autumnWillowActivate(t, g, me, willow, opp.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(willow)); err == nil {
		t.Error("a player the waiver does not name targeted the Willow")
	}
}

// "Until end of turn": the next turn the Willow has shroud against
// everyone again.
func TestAutumnWillowWaiverEndsAtEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	willow := effectstest.B12Push(g, me.ID, "Autumn Willow", "Legendary Creature — Avatar", autumnWillowOracle, 4, 4)
	if err := autumnWillowActivate(t, g, me, willow, me.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	waivers := func() int {
		n := 0
		g.WithWriteLock(func() {
			for _, e := range g.ScopedEffects {
				for _, m := range e.Mods {
					if m.Kind == game.ModWaiveShroud {
						n++
					}
				}
			}
		})
		return n
	}
	if waivers() != 1 {
		t.Fatalf("%d shroud waivers, want 1", waivers())
	}
	seat := g.Turn.ActiveSeat
	for g.Turn.ActiveSeat == seat {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if waivers() != 0 {
		t.Error("the shroud waiver outlived the turn")
	}
}
