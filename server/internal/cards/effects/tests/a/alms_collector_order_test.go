package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// alms_collector_order_test.go — #9712: "If an opponent would draw two or more
// cards, instead you and that player each draw a card", beside other
// replacement effects (CR 616.1, 616.2, 614.5).

const (
	almsOrderCollector  = "278e51fe-3cd9-4c82-bd81-2164771f8611"
	almsOrderReflection = "692a6833-3014-42f6-b1ad-333bb3292c65"
	almsOrderReach      = "c81ca8ff-92f3-481e-82f7-0673b6c74ea0"
	almsOrderDivination = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
)

func almsOrderPut(g *game.Game, p *game.Player, name, typeLine, oracle string) {
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine,
		OracleID: oracle, Power: 3, Toughness: 4, Owner: p.ID, Controller: p.ID})
}

// almsOrderHands returns each seat's hand growth since the call.
func almsOrderHands(g *game.Game) func(*game.Game) []int {
	var before []int
	for _, p := range g.Seats {
		effectstest.AuraSeedLibrary(p, 8)
		before = append(before, p.Hand.Size())
	}
	return func(g *game.Game) []int {
		var out []int
		for i, p := range g.Seats {
			out = append(out, p.Hand.Size()-before[i])
		}
		return out
	}
}

func almsOrderWant(t *testing.T, got []int, want ...int) {
	t.Helper()
	for i, w := range want {
		if got[i] != w {
			t.Errorf("hands grew by %v, want %v", got, want)
			return
		}
	}
}

// Thought Reflection makes the draw two cards, and Alms Collector applies to
// that. Reflection has applied to it already, so each player draws one.
func TestAlmsCollectorSeesADrawThoughtReflectionDoubled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	almsOrderPut(g, g.Seats[0], "Thought Reflection", "Enchantment", almsOrderReflection)
	almsOrderPut(g, g.Seats[1], "Alms Collector", "Creature — Cat Cleric", almsOrderCollector)
	grew := almsOrderHands(g)
	effectstest.CastCatalogSpell(t, g, "Reach Through Mists", "Instant — Arcane", almsOrderReach, nil)
	effectstest.PassPriorityAroundTable(t, g)
	almsOrderWant(t, grew(g), 1, 1)
}

// The other way round: the one card Alms Collector leaves is doubled, and it
// doesn't apply a second time (CR 614.5).
func TestAlmsCollectorAppliesOnceToADrawDoubledAfterIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	almsOrderPut(g, g.Seats[0], "Thought Reflection", "Enchantment", almsOrderReflection)
	almsOrderPut(g, g.Seats[1], "Alms Collector", "Creature — Cat Cleric", almsOrderCollector)
	grew := almsOrderHands(g)
	effectstest.CastCatalogSpell(t, g, "Divination", "Sorcery", almsOrderDivination, nil)
	effectstest.PassPriorityAroundTable(t, g)
	almsOrderWant(t, grew(g), 2, 1)
}

// Two Alms Collectors under different players: the drawing player chooses
// which applies, and the choice survives a restore.
func TestTwoAlmsCollectorsAskTheDrawingPlayer(t *testing.T) {
	for _, tc := range []struct {
		name       string
		reflection bool
		spell      string
		typeLine   string
		oracle     string
	}{
		{"an instruction to draw two", false, "Divination", "Sorcery", almsOrderDivination},
		{"one draw doubled", true, "Reach Through Mists", "Instant — Arcane", almsOrderReach},
	} {
		for pick := 0; pick < 2; pick++ {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			if tc.reflection {
				almsOrderPut(g, g.Seats[0], "Thought Reflection", "Enchantment", almsOrderReflection)
			}
			almsOrderPut(g, g.Seats[1], "Alms Collector", "Creature — Cat Cleric", almsOrderCollector)
			almsOrderPut(g, g.Seats[2], "Alms Collector", "Creature — Cat Cleric", almsOrderCollector)
			grew := almsOrderHands(g)
			effectstest.CastCatalogSpell(t, g, tc.spell, tc.typeLine, tc.oracle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			g = effectstest.RestoreThroughJSON(t, g)
			order := effectstest.B06ReplacementOrderFor(g, g.Seats[0].ID)
			if order == nil || len(order.ReplacementEffectIDs) != 2 {
				t.Fatalf("%s: the drawing player was not asked which Alms Collector applies: %+v", tc.name, order)
			}
			almsOrderWant(t, grew(g), 0, 0, 0)
			ids := order.ReplacementEffectIDs
			if err := g.ResolveReplacementOrder(order.ID, g.Seats[0].ID, []game.ReplacementEffectID{ids[pick], ids[1-pick]}); err != nil {
				t.Fatal(err)
			}
			want := []int{1, 0, 0}
			want[1+pick] = 1
			almsOrderWant(t, grew(g), want...)
			if len(g.PendingChoices) != 0 {
				t.Errorf("%s: still asking after the answer: %+v", tc.name, g.PendingChoices[0])
			}
		}
	}
}

// Two under one player are the same replacement: nothing to ask.
func TestTwoAlmsCollectorsOfOnePlayerApplyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	for range 2 {
		almsOrderPut(g, g.Seats[1], "Alms Collector", "Creature — Cat Cleric", almsOrderCollector)
	}
	grew := almsOrderHands(g)
	effectstest.CastCatalogSpell(t, g, "Divination", "Sorcery", almsOrderDivination, nil)
	effectstest.PassPriorityAroundTable(t, g)
	almsOrderWant(t, grew(g), 1, 1)
}
