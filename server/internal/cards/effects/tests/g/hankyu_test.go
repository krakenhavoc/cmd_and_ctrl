package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hankyuOracle = "940909b2-f59e-4f87-a119-675efd60a5bc"

func TestHankyuIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(hankyuOracle)
	if !ok || spec.Name != "Hankyu" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Hankyu: ok %v, spec %+v", ok, spec)
	}
}

func TestHankyuAimsThenFiresTheCountersRemovedFromItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bow := effectstest.DftABPush(g, me.ID, "Hankyu", "Artifact — Equipment", hankyuOracle, 0, 0)
	archer := effectstest.B12Creature(g, me.ID, "Archer", "Creature — Human Archer", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}")
	effectstest.B16Activate(t, g, me.ID, bow, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(archer)})
	effectstest.PassPriorityAroundTable(t, g)
	// The creature's own aim counters are not Hankyu's: the cost never takes them.
	g.WithWriteLock(func() { effectstest.BattlefieldCardPtr(t, g, archer).Counters = map[string]int{"aim": 5} })

	// Firing with no aim counters on Hankyu removes none and deals nothing.
	for i := 0; i < 2; i++ {
		effectstest.B16Activate(t, g, me.ID, archer, 0, game.ActivateAbilityParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		g.WithWriteLock(func() { effectstest.BattlefieldCardPtr(t, g, archer).Tapped = false })
	}
	if got := effectstest.CountersOn(g, bow, "aim"); got != 2 {
		t.Fatalf("%d aim counters on Hankyu, want 2", got)
	}
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, archer, 1, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	if got := effectstest.CountersOn(g, bow, "aim"); got != 0 {
		t.Errorf("%d aim counters on Hankyu after paying, want 0", got)
	}
	if got := effectstest.CountersOn(g, archer, "aim"); got != 5 {
		t.Errorf("the creature's own aim counters went from 5 to %d", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent at %d, want %d (two aim counters removed)", opp.Life, life-2)
	}
}

func TestHankyuFiresAtACreatureForTheCountRemoved(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bow := effectstest.DftABPush(g, me.ID, "Hankyu", "Artifact — Equipment", hankyuOracle, 0, 0)
	archer := effectstest.B12Creature(g, me.ID, "Archer", "Creature — Human Archer", 1, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}")
	effectstest.B16Activate(t, g, me.ID, bow, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(archer)})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { effectstest.BattlefieldCardPtr(t, g, bow).Counters = map[string]int{"aim": 3} })
	effectstest.B16Activate(t, g, me.ID, archer, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(ogre)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.OnBattlefieldByID(g, ogre) {
		t.Error("three aim counters did not kill the 3/3")
	}
}

func TestHankyuUnequippedGrantsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.DftABPush(g, me.ID, "Hankyu", "Artifact — Equipment", hankyuOracle, 0, 0)
	archer := effectstest.B12Creature(g, me.ID, "Archer", "Creature — Human Archer", 1, 1)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, archer, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("an unequipped creature activated Hankyu's ability")
	}
}
