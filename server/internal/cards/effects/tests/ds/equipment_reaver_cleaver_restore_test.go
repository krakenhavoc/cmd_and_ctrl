package testsds

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// #9185: The Reaver Cleaver's trigger used to be the Equipment's own, and a
// game saved with it on the stack names that row ("own:0", ADR 0041 P9). The
// row is retired, never triggers, and still resolves: the trigger's
// controller, who controls the Equipment, makes the Treasures.
func TestARestoredOldReaverCleaverTriggerMakesItsTreasures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, thief, victim := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	cleaver := effectstest.SeedEquipment(g, me.ID, "The Reaver Cleaver", effectstest.TheReaverCleaverOracle)
	effectstest.EquipTo(t, g, me.ID, cleaver, bear)

	// The thief attacks with the equipped creature, so the two controllers
	// differ, and the damage trigger is waiting on the stack.
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	effectstest.StealForTest(t, g, bear, thief.ID)
	for i := range g.Battlefield.Cards {
		g.Battlefield.Cards[i].SummonedThisTurn = false
	}
	if err := g.DeclareAttacker(bear, victim.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	for i := 0; i < 40 && len(g.StackMeta) == 0; i++ {
		effectstest.FinishBlockDeclarations(t, g)
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.CorpusRequireTriggeredStamp(t, effectstest.TriggerOnStack(g, bear), "grant:")

	// Rewrite the item as the server saved it before the trigger moved.
	var doc map[string]any
	if err := json.Unmarshal(effectstest.MustMarshal(t, g.CaptureSnapshot()), &doc); err != nil {
		t.Fatal(err)
	}
	stack := doc["stackMeta"].([]any)
	if len(stack) != 1 {
		t.Fatalf("setup: %d items on the stack, want the one trigger", len(stack))
	}
	item := stack[0].(map[string]any)
	item["controller"], item["owner"] = me.ID, me.ID
	item["sourceCardId"], item["oracleId"] = cleaver, effectstest.TheReaverCleaverOracle
	item["sourceObject"] = map[string]any{"id": cleaver, "epoch": 0}
	delete(item, "grantedBy")
	item["params"].(map[string]any)["ability"] = map[string]any{
		"key": effectstest.TheReaverCleaverOracle, "slot": "triggered", "ref": "own:0",
		"name": "The Reaver Cleaver — create that many Treasure tokens",
	}

	restored, err := effectstest.DecodeRestorePoint(t, effectstest.MustMarshal(t, doc)).RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	effectstest.CorpusRequireTriggeredStamp(t, effectstest.TriggerOnStack(restored, cleaver), "own:0")
	effectstest.PassPriorityAroundTable(t, restored)
	mine := effectstest.CountTreasuresControlledBy(restored, me.ID)
	theirs := effectstest.CountTreasuresControlledBy(restored, thief.ID)
	if mine != 3 || theirs != 0 {
		t.Errorf("the old trigger's controller made %d Treasures and the creature's %d, want 3 and 0", mine, theirs)
	}
}
