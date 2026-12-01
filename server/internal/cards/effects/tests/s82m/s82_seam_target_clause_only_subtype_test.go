package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_target_clause_only_subtype_test.go — S82 seam
// target-clause-only-subtype (#5639): Wall of Shadows' "can't be the target of
// spells that can target only Walls or of abilities that can target only
// Walls", read off the clause's declared OnlySubtype (CR 115.1: a spell's
// targets are what its "target [something]" phrase describes).

const (
	seamWallOfShadows = "0e6ff89e-9ae7-4dc3-98b7-05401c5df266"
	seamWordBlasting  = "8b391f24-992f-4cc0-ac4d-31456983fc03"
	seamBlasterMage   = "e5b35b54-77d9-4cb0-86a1-efc8e49aea09"
	seamChaosCharm    = "b81e5dbd-47a5-4994-91b7-e2a50c8e098d"
	seamMurder        = "938b4e2c-88d9-4637-bc00-e228920c9a78"
)

func TestSeamWallOfShadowsIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(seamWallOfShadows)
	if !ok {
		t.Fatal("Wall of Shadows is not registered")
	}
	if spec.Name != "Wall of Shadows" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// TestSeamEveryWallOnlyClauseDeclaresIt — the catalog's "target Wall" clauses
// whose spell or ability can target nothing else declare OnlySubtype "Wall".
func TestSeamEveryWallOnlyClauseDeclaresIt(t *testing.T) {
	for oracle, name := range map[string]string{
		seamWordBlasting:                       "Word of Blasting",
		"80559618-9dd9-4987-b3bc-1a1b5537bbc5": "Tunnel",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		if spec.Targets == nil || spec.Targets.OnlySubtype != "Wall" {
			t.Errorf("%s's clause does not declare it can target only Walls", name)
		}
	}
}

func seamPush(g *game.Game, owner uuid.UUID, name, typeLine, oracle, cost string, power, toughness int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
		Power: power, Toughness: toughness, Owner: owner, Controller: owner,
	})
}

func seamAlive(g *game.Game, id uuid.UUID) bool {
	return effectstest.FindBattlefieldCardForTest(g, id) != nil
}

// TestSeamWallOfShadowsRefusesASpellThatCanTargetOnlyWalls — Word of
// Blasting ("Destroy target Wall.") can't be aimed at Wall of Shadows, but an
// ordinary Wall is still a legal target and Murder ("target creature") still
// reaches Wall of Shadows.
func TestSeamWallOfShadowsRefusesASpellThatCanTargetOnlyWalls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	shadows := seamPush(g, opp.ID, "Wall of Shadows", "Creature — Wall", seamWallOfShadows, "{1}{B}{B}", 0, 1)
	other := seamPush(g, opp.ID, "Test Wall", "Creature — Wall", "", "{1}", 0, 5)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "RR")
	word := effectstest.HandCardOf(g, me, "Word of Blasting", "Instant", "{1}{R}", seamWordBlasting)
	if err := g.CastSpell(me.ID, word, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(shadows)}); err == nil {
		t.Fatal("Word of Blasting targeted Wall of Shadows")
	}
	if err := g.CastSpell(me.ID, word, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(other)}); err != nil {
		t.Fatalf("Word of Blasting at another Wall: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if seamAlive(g, other) {
		t.Error("the other Wall survived Word of Blasting")
	}

	effectstest.FloatForTest(g, me, "BBB")
	murder := effectstest.HandCardOf(g, me, "Murder", "Instant", "{1}{B}{B}", seamMurder)
	if err := g.CastSpell(me.ID, murder, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(shadows)}); err != nil {
		t.Fatalf("Murder (target creature) at Wall of Shadows: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if seamAlive(g, shadows) {
		t.Error("Murder did not destroy Wall of Shadows")
	}
}

// TestSeamWallOfShadowsRefusesAnAbilityThatCanTargetOnlyWalls — Blaster
// Mage's "Destroy target Wall." is an ability that can target only Walls.
func TestSeamWallOfShadowsRefusesAnAbilityThatCanTargetOnlyWalls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mage := effectstest.B12Push(g, me.ID, "Blaster Mage", "Creature — Human Spellshaper", seamBlasterMage, 2, 2)
	shadows := seamPush(g, opp.ID, "Wall of Shadows", "Creature — Wall", seamWallOfShadows, "{1}{B}{B}", 0, 1)
	other := seamPush(g, opp.ID, "Test Wall", "Creature — Wall", "", "{1}", 0, 5)
	discard := effectstest.HandCardOf(g, me, "Spare", "Creature — Bear", "", "")
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "R")
	if err := g.ActivateCatalogAbility(me.ID, mage, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}, Targets: effectstest.CardTarget(shadows)}); err == nil {
		t.Fatal("Blaster Mage's ability targeted Wall of Shadows")
	}
	if err := g.ActivateCatalogAbility(me.ID, mage, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}, Targets: effectstest.CardTarget(other)}); err != nil {
		t.Fatalf("Blaster Mage at another Wall: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if seamAlive(g, other) {
		t.Error("the other Wall survived")
	}
	if !seamAlive(g, shadows) {
		t.Error("Wall of Shadows left the battlefield")
	}
}

// TestSeamWallOfShadowsAndAModalSpell — Chaos Charm: with "Destroy target
// Wall." chosen the spell can target only Walls (CR 700.2a: the mode is chosen
// as it is cast), so it is refused; with "deals 1 damage to target creature"
// chosen it is not.
func TestSeamWallOfShadowsAndAModalSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	shadows := seamPush(g, opp.ID, "Wall of Shadows", "Creature — Wall", seamWallOfShadows, "{1}{B}{B}", 0, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "R")
	charm := effectstest.HandCardOf(g, me, "Chaos Charm", "Instant", "{R}", seamChaosCharm)
	if err := g.CastSpell(me.ID, charm, game.CastSpellParams{Strict: true, Modes: []int{0}, Targets: effectstest.CardTarget(shadows)}); err == nil {
		t.Fatal("Chaos Charm's Wall mode targeted Wall of Shadows")
	}
	if err := g.CastSpell(me.ID, charm, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(shadows)}); err != nil {
		t.Fatalf("Chaos Charm's creature mode at Wall of Shadows: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if seamAlive(g, shadows) {
		t.Error("1 damage did not kill the 0/1 Wall of Shadows")
	}
}

// TestSeamWallOfShadowsPreventsDamageFromCreaturesItBlocks — its other
// ability, Wall of Vapor's prevention.
func TestSeamWallOfShadowsPreventsDamageFromCreaturesItBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	shadows := effectstest.B12Push(g, me.ID, "Wall of Shadows", "Creature — Wall", seamWallOfShadows, 0, 1)
	blocked := effectstest.B12Creature(g, opp.ID, "Blocked Bear", "Creature — Bear", 2, 2)
	free := effectstest.B12Creature(g, opp.ID, "Free Bear", "Creature — Bear", 2, 2)
	effectstest.CrtBlock(g, shadows, blocked, me.ID)
	effectstest.Damage(t, g, blocked, shadows, 2)
	if got := effectstest.DamageOn(t, g, shadows); got != 0 {
		t.Errorf("a creature it blocks dealt it %d", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, shadows, "defender") {
		t.Error("Wall of Shadows has no defender")
	}
	effectstest.Damage(t, g, free, shadows, 1)
	if got := effectstest.DamageOn(t, g, shadows); got != 1 {
		t.Errorf("a creature it is not blocking dealt it %d, want 1", got)
	}
}
