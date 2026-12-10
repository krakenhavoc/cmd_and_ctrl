package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S9-21 (#6479): Surprise, Nerd! turns until-end-of-turn pumps into shrinks.

const (
	seam921SurpriseNerd = "9e92ea55-7c9b-4b3d-b579-d3a76259c74a"
	seam921GiantGrowth  = "5748ebf1-24e3-499d-ab7c-c2cebd462a24"
)

func seam921PushSurprise(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Surprise, Nerd!",
		TypeLine: "Enchantment", OracleID: seam921SurpriseNerd, Owner: owner, Controller: owner, Keywords: []string{"flash"}})
}

func seam921Register(t *testing.T, g *game.Game, id uuid.UUID, d func() game.Duration, mods ...game.Mod) {
	t.Helper()
	g.WithWriteLock(func() {
		if !g.RegisterScopedEffectForEffect(id, g.PinnedObjectsLocked(id), mods, d(), "a test effect") {
			t.Fatal("the effect was not registered")
		}
	})
}

func TestSeam921SurpriseNerdTurnsGiantGrowthIntoAShrink(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 4, 4)
	seam921PushSurprise(g, me.ID)
	effectstest.CastFromHandForTest(t, g, me, "Giant Growth", "Instant", "", seam921GiantGrowth,
		game.CastSpellParams{Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 1 || tough != 1 {
		t.Fatalf("Giant Growth under Surprise, Nerd! left the creature %d/%d, want 1/1", p, tough)
	}
	// The shrink lasts until end of turn, as the pump would have.
	effectstest.ToNextUpkeep(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("next turn the creature is %d/%d, want 4/4", p, tough)
	}
}

func TestSeam921SurpriseNerdOnlyTheUntilEndOfTurnPlusHalves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 5, 5)

	// A pump made before Surprise, Nerd! arrived stays a pump.
	seam921Register(t, g, bear, g.UntilEndOfTurnDuration, game.ModifyPTMod(1, 1))
	surprise := seam921PushSurprise(g, me.ID)
	g.BumpLayerVersionForTest()
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 6 || tough != 6 {
		t.Fatalf("an earlier pump changed: the creature is %d/%d, want 6/6", p, tough)
	}
	// +2/-1: only the + half is replaced, and a keyword the same effect
	// gives is still given.
	seam921Register(t, g, bear, g.UntilEndOfTurnDuration, game.ModifyPTMod(2, -1), game.AddKeywordsMod("trample"))
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 4 || tough != 5 {
		t.Errorf("+2/-1 under Surprise, Nerd! left the creature %d/%d, want 4/5", p, tough)
	}
	if !effectstest.P1g2HasKeyword(g, bear, "trample") {
		t.Error("the effect's trample was not granted")
	}
	// A pump that is not until end of turn is untouched.
	seam921Register(t, g, bear, game.IndefiniteDuration, game.ModifyPTMod(1, 1))
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 5 || tough != 6 {
		t.Errorf("an indefinite +1/+1 was turned: the creature is %d/%d, want 5/6", p, tough)
	}
	// Surprise, Nerd! gone: a new pump is a pump.
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(surprise); err != nil {
			t.Fatalf("remove Surprise, Nerd!: %v", err)
		}
	})
	seam921Register(t, g, bear, g.UntilEndOfTurnDuration, game.ModifyPTMod(3, 3))
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 8 || tough != 9 {
		t.Errorf("after Surprise, Nerd! left, +3/+3 left the creature %d/%d, want 8/9", p, tough)
	}
}

func TestSeam921SurpriseNerdIsRegistered(t *testing.T) {
	spec, ok := effects.Lookup(seam921SurpriseNerd)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.InvertsUntilEndOfTurnPumps {
		t.Fatalf("Surprise, Nerd!: %+v", spec)
	}
}
