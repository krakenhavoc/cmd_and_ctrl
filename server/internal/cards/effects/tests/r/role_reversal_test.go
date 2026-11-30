package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// role_reversal_test.go — S82 seam shared-type-target-pair (#5458, #5520).

const roleReversalOracle = "8be783b2-7394-411a-8ab5-a8fffe8d714c"

func roleReversalRefs(a, b uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: a, Slot: 0}, {Kind: game.TargetCard, ID: b, Slot: 1}}
}

func TestRoleReversalIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(roleReversalOracle)
	if !ok {
		t.Fatal("Role Reversal is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

// CR 110.4, CR 601.2c, CR 701.12b: two permanents that share a permanent
// type swap controllers; a pair that shares none is refused.
func TestRoleReversalExchangesPermanentsThatShareAPermanentType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Permanent(g, me.ID, "Mine", "Artifact Creature — Golem")
	theirs := effectstest.B12Permanent(g, opp.ID, "Theirs", "Creature — Bear")
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Role Reversal", "Sorcery", roleReversalOracle, roleReversalRefs(mine, land)); err == nil {
		t.Error("a creature and a land, which share no permanent type, were accepted")
	}
	effectstest.CastCatalogSpell(t, g, "Role Reversal", "Sorcery", roleReversalOracle, roleReversalRefs(mine, theirs))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ControllerOf(t, g, mine) != opp.ID || effectstest.ControllerOf(t, g, theirs) != me.ID {
		t.Error("control was not exchanged")
	}
}

// CR 110.4: Kindred is a card type but not a permanent type, so two
// Kindred permanents with nothing else in common do not share one.
func TestRoleReversalKindredIsNotAPermanentType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	art := effectstest.B12Permanent(g, me.ID, "Kindred Artifact", "Kindred Artifact — Faerie")
	ench := effectstest.B12Permanent(g, opp.ID, "Kindred Enchantment", "Kindred Enchantment — Faerie")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Role Reversal", "Sorcery", roleReversalOracle, roleReversalRefs(art, ench)); err == nil {
		t.Error("two Kindred permanents with no permanent type in common were accepted")
	}
	theirArt := effectstest.B12Permanent(g, opp.ID, "Their Artifact", "Artifact")
	effectstest.CastCatalogSpell(t, g, "Role Reversal", "Sorcery", roleReversalOracle, roleReversalRefs(art, theirArt))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ControllerOf(t, g, art) != opp.ID || effectstest.ControllerOf(t, g, theirArt) != me.ID {
		t.Error("two artifacts were not exchanged")
	}
}

// CR 608.2b: a pick that no longer shares a permanent type as the spell
// resolves is illegal, and the exchange (all or nothing, CR 701.12a) does
// not happen.
func TestRoleReversalRechecksTheSharedTypeOnResolution(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Permanent(g, me.ID, "Mine", "Artifact Creature — Golem")
	theirs := effectstest.B12Permanent(g, opp.ID, "Theirs", "Artifact — Relic")
	effectstest.CastCatalogSpell(t, g, "Role Reversal", "Sorcery", roleReversalOracle, roleReversalRefs(mine, theirs))
	// The opponent's artifact stops being an artifact before resolution.
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == theirs {
				g.Battlefield.Cards[i].TypeLine = "Enchantment — Relic"
			}
		}
		g.BumpLayerVersionForTest()
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ControllerOf(t, g, mine) != me.ID || effectstest.ControllerOf(t, g, theirs) != opp.ID {
		t.Error("control was exchanged with a pick that no longer shares a permanent type")
	}
}
