package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Whenever you cast a spell with cascade" sees cascade the spell was given, and
// not a card that only gives cascade to other spells.

func firstDoctorTriggersOn(t *testing.T, nexus bool, name, typeLine, cost, oracle string) bool {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	doctor := effectstest.PushCatalogPermanent(g, me.ID, "The First Doctor", "Legendary Creature — Time Lord Doctor",
		"5611b70d-f8d1-4a8f-b9a2-a356264a7c46", false)
	if nexus {
		effectstest.PushCatalogPermanent(g, me.ID, "Maelstrom Nexus", "Enchantment", maelstromNexusOracle, false)
	}
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
		Layout: "normal", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4 && effectstest.TriggerOrderPrompt(g) != nil; i++ {
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Source == doctor {
			return true
		}
	}
	for _, it := range g.StackMeta {
		if it.SourceCardID == doctor {
			return true
		}
	}
	return false
}

const maelstromNexusOracle = "b1c346a4-fc9b-474a-9d51-cac168e363fa"

func TestTheFirstDoctorSeesGrantedCascadeAndNotTheGrantingCard(t *testing.T) {
	if !firstDoctorTriggersOn(t, false, "Enlisted Wurm", "Creature — Wurm", "{4}{G}{W}", "69191459-36ca-4e71-b4bb-0270c4cdaee9") {
		t.Error("no trigger for a spell that prints cascade")
	}
	if !firstDoctorTriggersOn(t, true, "Bear", "Creature — Bear", "{1}{G}", "") {
		t.Error("no trigger for a spell Maelstrom Nexus gave cascade")
	}
	if firstDoctorTriggersOn(t, false, "Bear", "Creature — Bear", "{1}{G}", "") {
		t.Error("triggered for a spell with no cascade")
	}
	if firstDoctorTriggersOn(t, false, "Maelstrom Nexus", "Enchantment", "{W}{U}{B}{R}{G}", maelstromNexusOracle) {
		t.Error("triggered for Maelstrom Nexus, which gives cascade and has none")
	}
}
