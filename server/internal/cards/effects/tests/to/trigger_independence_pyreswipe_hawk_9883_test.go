package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_pyreswipe_hawk_9883_test.go — #9883 (data144,
// seeds 14411801 r9, 14411803 r12–r13, 14410500 r9–r10): Pyreswipe Hawk's
// attack trigger ("it gets +X/+0 until end of turn, where X is the greatest
// mana value among artifacts you control") was a closure, so every batch it
// sat in asked "The game can't yet compare Pyreswipe Hawk's trigger with
// the others": two Hawks attacking together, and a Hawk beside Hermes,
// Overseer of Elpis' scry 2. It now declares a read of its controller's
// artifacts (FootprintCondArtifacts) and a pump of itself.

const i9883HawkOracle = "35a03b0f-9dac-476a-97e9-67767c1e453e"

// i9883Table seats a 4/4 Hawk (or two) and a vanilla {3} artifact for
// seat 0, and returns the Hawks.
func i9883Table(t *testing.T, hawks int, setup func(g *game.Game, me *game.Player)) (*game.Game, *game.Player, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plain Idol",
		TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
	var ids []uuid.UUID
	for i := 0; i < hawks; i++ {
		ids = append(ids, effectstest.B12Push(g, me.ID, "Pyreswipe Hawk", "Creature — Elemental Bird", i9883HawkOracle, 4, 4))
	}
	if setup != nil {
		setup(g, me)
	}
	return g, me, opp, ids
}

func i9883Attack(t *testing.T, g *game.Game, opp *game.Player, ids []uuid.UUID) {
	t.Helper()
	m := map[uuid.UUID]uuid.UUID{}
	for _, id := range ids {
		m[id] = opp.ID
	}
	declareAt(t, g, m)
}

func i9883Power(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.EffectivePower(t, g, id)
}

// Two Hawks attack: each pumps itself by the {3} artifact's mana value, and
// neither changes an artifact, so the order can't show.
func TestTwoPyreswipeHawksAttackingDoNotAsk(t *testing.T) {
	g, _, opp, hawks := i9883Table(t, 2, nil)
	i9883Attack(t, g, opp, hawks)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("two Hawks asked: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range hawks {
		if p := i9883Power(t, g, id); p != 7 {
			t.Errorf("a Hawk has power %d, want 7 (4 + the artifact's mana value 3)", p)
		}
	}
}

// A Hawk (a Bird) attacks beside Hermes' scry 2: a scry touches only the
// library.
func TestPyreswipeHawkBesideHermesScryDoesNotAsk(t *testing.T) {
	g, _, opp, hawks := i9883Table(t, 1, func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Hermes, Overseer of Elpis", "Legendary Creature — Elder Wizard", effectstest.OracleByName("Hermes, Overseer of Elpis"), 2, 4)
	})
	i9883Attack(t, g, opp, hawks)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("the Hawk beside Hermes' scry asked: %q", c.TriggerOrderWhy)
	}
}

// Goldspan Dragon's attack makes a Treasure, an artifact under the Hawk's
// controller: the Hawk reads that set as it resolves, so the batch still
// asks.
func TestPyreswipeHawkBesideAnArtifactMakerStillAsks(t *testing.T) {
	g, _, opp, hawks := i9883Table(t, 1, func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Goldspan Dragon", "Creature — Dragon", effectstest.OracleByName("Goldspan Dragon"), 4, 4)
	})
	var dragon uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Goldspan Dragon" {
			dragon = c.InstanceID
		}
	}
	i9883Attack(t, g, opp, append(hawks, dragon))
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("the Hawk beside Goldspan Dragon's Treasure did not ask")
	}
}
