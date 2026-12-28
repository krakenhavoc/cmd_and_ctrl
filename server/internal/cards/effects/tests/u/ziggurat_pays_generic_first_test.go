package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Two Ancient Ziggurats and Sol Ring are floating. A {2} creature is paid with
// the Ziggurats' mana, which can pay for nothing but creatures, so Sol Ring's
// {C}{C} is left for the next artifact (ADR 0040 §4).
func TestAncientZigguratPaysAGenericCostBeforeSolRing(t *testing.T) {
	const ziggurat, solRing = "0baabe39-72ae-47bd-a095-cbf7eb8a6361", "6ad8011d-3471-4369-9d68-b264cc027487"
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	push := func(name, typeLine, oracle string) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name,
			TypeLine: typeLine, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	}
	for range 2 {
		effectstest.ActivateManaFor(t, g, me.ID, push("Ancient Ziggurat", "Land", ziggurat), 0, game.ManaAbilityParams{})
		effectstest.RiderAnswerManaPicks(t, g, me.ID, "G")
	}
	effectstest.ActivateManaFor(t, g, me.ID, push("Sol Ring", "Artifact", solRing), 0, game.ManaAbilityParams{})

	effectstest.CastFromHandForTest(t, g, me, "Pili-Pala", "Artifact Creature — Scarecrow", "{2}", "", effectstest.Strict)
	if me.ManaPool.Total() != 2 || me.ManaPool.CountColor("C") != 2 {
		t.Fatalf("left %+v, want Sol Ring's {C}{C}", me.ManaPool)
	}
	effectstest.PassPriorityAroundTable(t, g)
}
