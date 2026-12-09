package testst

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_zabulous_cosplayer_test.go — S82 GAP11 k003 (seam S11-03, #6479): "As
// The Zabulous Cosplayer enters and at the beginning of your upkeep, choose a
// tournament-legal non-Aura permanent card at random. The Zabulous Cosplayer
// becomes a copy of that card, except it has this ability."

const k003CosplayerOracle = "87b644f5-904b-4917-bb8c-c2c19aa576aa"

// k003Pool is a catalog card pool whose cards carry legalities.
type k003Pool struct {
	cards []game.Card
	legal map[string][]string
}

func (p k003Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		f := game.FactsOfCatalogCard(c)
		f.Legal = p.legal[c.OracleID]
		out = append(out, f)
	}
	return out
}

func (p k003Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

// k003InstallPool makes the one tournament-legal non-Aura permanent card in
// the pool `name`, beside an Aura, an instant and a creature legal only in
// Commander, none of which may be chosen.
func k003InstallPool(t *testing.T, name string) {
	t.Helper()
	pool := k003Pool{
		cards: []game.Card{
			{OracleID: "pool-pick", Name: name, TypeLine: "Creature — Beast", ManaCost: "{2}{G}", Power: 3, Toughness: 3},
			{OracleID: "pool-aura", Name: "Pool Aura", TypeLine: "Enchantment — Aura", ManaCost: "{W}"},
			{OracleID: "pool-instant", Name: "Pool Instant", TypeLine: "Instant", ManaCost: "{R}"},
			{OracleID: "pool-commander-only", Name: "Pool Banned", TypeLine: "Creature — Golem", ManaCost: "{4}", Power: 9, Toughness: 9},
		},
		legal: map[string][]string{
			"pool-pick":           {"vintage", "legacy"},
			"pool-aura":           {"vintage"},
			"pool-instant":        {"vintage"},
			"pool-commander-only": {"commander"},
		},
	}
	prev := game.CatalogCardPool
	game.CatalogCardPool = pool
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func k003Layered(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func k003HasCosplayerAbility(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	c := k003Layered(t, g, id)
	return strings.Contains(game.CatalogKey(c), game.GrantKey("the-zabulous-cosplayer/random-copy"))
}

func TestK003ZabulousCosplayerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(k003CosplayerOracle)
	if !ok || spec.Name != "The Zabulous Cosplayer" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("The Zabulous Cosplayer: %+v, registered %v", spec, ok)
	}
}

// It enters as a copy of the one tournament-legal non-Aura permanent card
// (never a 0/0), with this ability; a Clone that copies it then becomes a new
// random card as it enters, with this ability; and at the beginning of its
// controller's upkeep each of them becomes another.
func TestK003ZabulousCosplayerEntersAsARandomCardAndKeepsTheAbility(t *testing.T) {
	k003InstallPool(t, "Pool Bear")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cos := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: cos, Name: "The Zabulous Cosplayer", TypeLine: "Legendary Creature — Human Shapeshifter",
		OracleID: k003CosplayerOracle, ManaCost: "{2}{U}{R}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, cos, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Cosplayer: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(cos) {
		t.Fatal("the Cosplayer died as a 0/0: it did not enter as a copy")
	}
	if c := k003Layered(t, g, cos); c.Name != "Pool Bear" || c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Fatalf("the Cosplayer entered as %s %d/%d, want Pool Bear 3/3", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	if !k003HasCosplayerAbility(t, g, cos) {
		t.Fatal("the copy does not have the Cosplayer's ability")
	}

	// A Clone copying it copies the exception, so its own "as enters" draws again.
	k003InstallPool(t, "Pool Ox")
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, cos)
	g.RunStateChecksForTest()
	if c := k003Layered(t, g, clone); c.Name != "Pool Ox" {
		t.Fatalf("the Clone entered as %q, want Pool Ox (the copied ability's random card)", c.Name)
	}
	if !k003HasCosplayerAbility(t, g, clone) {
		t.Error("the Clone does not have the Cosplayer's ability")
	}
	if c := k003Layered(t, g, cos); c.Name != "Pool Bear" {
		t.Errorf("the Cosplayer changed to %q when the Clone entered", c.Name)
	}

	// Upkeep: both become a copy of the next random card.
	k003InstallPool(t, "Pool Wurm")
	effectstest.AdvanceToUpkeepOf(t, g, g.Turn.ActiveSeat)
	for range 6 {
		effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Stack.Size() == 0 && len(g.PendingChoices) == 0 {
			break
		}
	}
	for _, id := range []uuid.UUID{cos, clone} {
		if c := k003Layered(t, g, id); c.Name != "Pool Wurm" {
			t.Errorf("after the upkeep %s is %q, want Pool Wurm", id, c.Name)
		}
		if !k003HasCosplayerAbility(t, g, id) {
			t.Errorf("after the upkeep %s lost the ability", id)
		}
	}
}
