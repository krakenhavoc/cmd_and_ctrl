package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b889_test.go — Antiquities, batch 889 (#5640): lands, artifacts.

const (
	oldB889Workshop = "ba284fe6-bb29-455c-8321-9714a0cdc05e"
	oldB889Ram      = "e7b91fba-8d96-4040-95e8-f0023b65c497"
)

func TestOldB889EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB889Workshop: "Mishra's Workshop", oldB889Ram: "Battering Ram",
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

func TestOldB889WorkshopAddsThreeManaForArtifactSpellsOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shop := effectstest.PushCatalogPermanent(g, me.ID, "Mishra's Workshop", "Land", oldB889Workshop, false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, shop, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the Workshop: %v", err)
	}
	if got := me.ManaPool.Total(); got != 3 {
		t.Fatalf("mana in the pool = %d, want 3", got)
	}
	cost, _ := game.ParseCost("{3}")
	rock := game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{3}"}
	bear := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{3}"}
	if !me.ManaPool.CanPayFor(cost, 0, game.ManaSpendForCast(rock)) {
		t.Error("refused an artifact spell")
	}
	if me.ManaPool.CanPayFor(cost, 0, game.ManaSpendForCast(bear)) {
		t.Error("paid for a creature spell")
	}
	if me.ManaPool.CanPayFor(cost, 0, game.ManaSpendForAbility(rock)) {
		t.Error("paid to activate an artifact's ability; the text says cast spells only")
	}
	bearID, rockID := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: bearID, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{3}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: rockID, Name: "Rock", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, bearID, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("the Workshop's mana cast a creature spell")
	}
	if err := g.CastSpell(me.ID, rockID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the Workshop's mana could not cast an artifact: %v", err)
	}
}

func oldB889PushRam(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Battering Ram", "Artifact Creature — Construct", oldB889Ram, 1, 1)
}

func TestOldB889RamGainsBandingAtTheBeginningOfCombatOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ram := oldB889PushRam(g, me.ID)
	if effectstest.HasKeywordOnBattlefield(t, g, ram, game.KeywordBanding) {
		t.Fatal("the Ram has banding before combat")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, ram, game.KeywordBanding) {
		t.Fatal("the Ram has no banding after the beginning of combat trigger")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if effectstest.HasKeywordOnBattlefield(t, g, ram, game.KeywordBanding) {
		t.Error("the Ram kept banding past the end of combat")
	}
}

func TestOldB889RamDoesNotGainBandingOnAnotherPlayersTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	ram := oldB889PushRam(g, opp.ID)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasKeywordOnBattlefield(t, g, ram, game.KeywordBanding) {
		t.Error("the Ram gained banding in its controller's opponent's combat")
	}
}

func oldB889Block(t *testing.T, g *game.Game, ram, blocker uuid.UUID) {
	t.Helper()
	opp := g.Seats[1]
	effectstest.Pr7bAttack(t, g, opp.ID, ram)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{blocker: ram})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldB889RamDestroysAWallThatBlocksItAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ram := oldB889PushRam(g, me.ID)
	wall := effectstest.B12Creature(g, opp.ID, "Wall of Stone", "Creature — Wall", 0, 8)
	oldB889Block(t, g, ram, wall)
	if g.Battlefield.Contains(wall) {
		t.Error("the Wall survived the end of combat")
	}
}

func TestOldB889RamLeavesANonWallBlockerAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ram := oldB889PushRam(g, me.ID)
	bear := effectstest.B12Creature(g, opp.ID, "Grizzly Bears", "Creature — Bear", 2, 8)
	oldB889Block(t, g, ram, bear)
	if !g.Battlefield.Contains(bear) {
		t.Error("a non-Wall blocker was destroyed")
	}
}

func TestOldB889RamDoesNotDestroyAWallItBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	// The Ram is the blocker here: the trigger is "becomes blocked", not "blocks".
	ram := oldB889PushRam(g, opp.ID)
	wall := effectstest.B12Creature(g, me.ID, "Wall of Stone", "Creature — Wall", 3, 8)
	effectstest.Pr7bAttack(t, g, opp.ID, wall)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{ram: wall})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(wall) {
		t.Error("the Ram destroyed a Wall it blocked")
	}
}
