package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_golden_city_8089_test.go — #8089: The Golden
// City of Orazca's "whenever one or more creatures you control deal combat
// damage to a player, create a Treasure token. Then draw a card if you
// have the city's blessing" ended in a closure, so a batch it was in asked
// "can't yet compare" whatever was beside it (trig51's P3 5151306 T6). The
// draw is a declared If on the blessing now. The blessing is never lost
// (CR 702.131c), so once its controller has it the condition is settled;
// before then the Treasure, or another item's permanent, can give it
// (CR 702.131b), and the order can decide whether the draw happens.

var goldenCity8089 = effectstest.PlaneFixture{Oracle: "3c200cc0-02b1-4a32-a910-5cd3c4d716b7", Name: "The Golden City of Orazca", TypeLine: "Plane — Ixalan"}

const goldenCityCombatRow = "The Golden City of Orazca — create a Treasure token, then draw a card if you have the city's blessing"

func TestGoldenCityCombatRowDeclaresTreasureThenBlessingDraw(t *testing.T) {
	for _, r := range game.CatalogTriggers(goldenCity8089.Oracle) {
		if r.Key != goldenCityCombatRow {
			continue
		}
		if len(r.Footprint) == 0 {
			t.Fatal("the combat row declares no footprint")
		}
		return
	}
	t.Fatal("no combat row on The Golden City of Orazca")
}

// goldenCityHit seats Ongoing Investigation and a bear under the planar
// controller, gives them `filler` more permanents (and the blessing when
// blessed), and has the bear deal combat damage to an opponent: Golden
// City's Treasure beside Ongoing Investigation's Clue.
func goldenCityHit(t *testing.T, blessed bool, filler int) (*game.Game, *game.Player) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, goldenCity8089)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Ongoing Investigation", "Enchantment", ongoingInvestigationOracle, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	for range filler {
		effectstest.PushVanillaCreature(g, me.ID, "Filler", 1, 1)
	}
	if blessed {
		g.WithWriteLock(func() { me.CitysBlessing = true })
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: bear, Target: opp.ID, Actor: me.ID, Amount: 2, Combat: true})
	})
	g.RunStateChecksForTest()
	return g, me
}

// With the blessing held, the Treasure and the draw beside the Clue are
// the same game in either order: no prompt, and all three happen.
func TestGoldenCityWithTheBlessingBesideOngoingInvestigationDoesNotAsk(t *testing.T) {
	g, me := goldenCityHit(t, true, 0)
	if !effects.YouHaveTheCitysBlessing(g, me.ID) {
		t.Fatal("fixture: no blessing")
	}
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if n := effectstest.ItemsFromPlane(g, effectstest.PlaneID(g, goldenCity8089.Oracle)); n != 1 {
		t.Fatalf("%d Golden City triggers on the stack, want 1", n)
	}
	hand := handSize(g, me)
	treasures := len(effectstest.BattlefieldIDsNamed(g, "Treasure"))
	clues := len(effectstest.BattlefieldIDsNamed(g, "Clue"))
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		if len(g.PendingChoices) > 0 {
			t.Fatalf("unexpected choice while resolving: %+v", g.PendingChoices[len(g.PendingChoices)-1])
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := handSize(g, me) - hand; got != 1 {
		t.Errorf("drew %d, want Golden City's one draw", got)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Treasure")) - treasures; n != 1 {
		t.Errorf("%d Treasures made, want 1", n)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Clue")) - clues; n != 1 {
		t.Errorf("%d Clues made, want 1", n)
	}
}

// Without the blessing, at eight permanents the Clue resolving first
// makes the ninth and the Treasure the tenth, before the blessing is
// read (CR 702.131b): the draw can depend on the order, so it asks.
func TestGoldenCityWithoutTheBlessingStillAsks(t *testing.T) {
	g, me := goldenCityHit(t, false, 6)
	if effects.YouHaveTheCitysBlessing(g, me.ID) {
		t.Fatal("fixture: the blessing is already held")
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Golden City without the blessing beside Ongoing Investigation didn't ask")
	} else if ch.TriggerOrderWhy == "" {
		t.Error("the prompt gives no reason")
	} else {
		t.Log(ch.TriggerOrderWhy)
	}
}
