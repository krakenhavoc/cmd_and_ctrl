package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// spare_changeling_test.go — S9-14: the cast's "an additional cost was
// paid" fact, read by a graveyard trigger.

const (
	spareChangelingOracle = "4e3fc1a8-8510-4bec-9b5e-eb988ee9a7a4"
	spareBurstLightning   = "ac2086fe-98ee-4280-9c7c-c5c2d6548a8b"
	spareBoneSplinters    = "0c936582-d4c0-4da8-bc7e-49da5a433939"
)

func spareTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMainOf(t, g, 0)
	c := game.NewCard("Spare Changeling", me.ID)
	c.TypeLine, c.OracleID, c.ManaCost = "Artifact Creature — Shapeshifter Treasure", spareChangelingOracle, "{1}{B/R}"
	me.Graveyard.PushTop(c)
	return g, me, opp, c.InstanceID
}

func spareHandSpell(me *game.Player, name, typeLine, cost, oracle string) uuid.UUID {
	c := game.NewCard(name, me.ID)
	c.TypeLine, c.ManaCost, c.OracleID = typeLine, cost, oracle
	me.Hand.PushTop(c)
	return c.InstanceID
}

func TestSpareChangelingReturnsWhenYouKick(t *testing.T) {
	g, me, opp, spare := spareTable(t)
	bolt := spareHandSpell(me, "Burst Lightning", "Instant", "{R}", spareBurstLightning)
	effectstest.FloatForTest(g, me, "RCCCC")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, OptionalCosts: []int{0},
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast kicked: %v", err)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(spare) {
		t.Fatal("Spare Changeling did not return after a kicked cast")
	}
}

func TestSpareChangelingReturnsForAMandatoryAdditionalCost(t *testing.T) {
	g, me, opp, spare := spareTable(t)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	splinters := spareHandSpell(me, "Bone Splinters", "Sorcery", "{B}", spareBoneSplinters)
	effectstest.FloatForTest(g, me, "B")
	if err := g.CastSpell(me.ID, splinters, game.CastSpellParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder},
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(spare) {
		t.Fatal("Spare Changeling did not return after a sacrifice as an additional cost")
	}
}

func TestSpareChangelingStaysWithoutAnAdditionalCost(t *testing.T) {
	g, me, opp, spare := spareTable(t)
	bolt := spareHandSpell(me, "Burst Lightning", "Instant", "{R}", spareBurstLightning)
	effectstest.FloatForTest(g, me, "R")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast unkicked: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(spare) {
		t.Fatal("Spare Changeling left the graveyard on a cast with no additional cost")
	}
}

func TestSpareChangelingIgnoresAnOpponentsKick(t *testing.T) {
	g, me, opp, spare := spareTable(t)
	bolt := spareHandSpell(opp, "Burst Lightning", "Instant", "{R}", spareBurstLightning)
	effectstest.FloatForTest(g, opp, "RCCCC")
	if err := g.CastSpell(opp.ID, bolt, game.CastSpellParams{OptionalCosts: []int{0},
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
		t.Fatalf("opponent's kicked cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(spare) {
		t.Fatal("Spare Changeling returned on an opponent's additional cost")
	}
}
