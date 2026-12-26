package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_goad_ends_test.go — #7710: each goad effect still
// schedules the legacy "goad — the goad ends" delayed trigger for its
// goader's next upkeep (#1598, #7228), which ends nothing in this
// binary. Two of them from different sources asked their controller to
// order them (21 of 991 prompts in the trig29 audit, 18 of them holding
// only these items): "Laser Screwdriver's trigger is handled by the
// players, so the game can't tell whether the order matters."
func TestTwoGoadEndsTriggersAreNotAskedAbout(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("active seat %d, want 0", g.Turn.ActiveSeat)
	}
	first := effectstest.PushBattlefieldCreature(g, me.ID)
	second := effectstest.PushBattlefieldCreature(g, me.ID)
	// Walls, so the goad's attack requirement asks nothing of the walk to
	// the next upkeep.
	bear := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Keywords: []string{"defender"}})
	wolf := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Other Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Keywords: []string{"defender"}})
	goad := func(src, victim uuid.UUID) {
		t.Helper()
		var card game.Card
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == src {
				card = c
			}
		}
		item := game.NewTriggeredItem(&card, "goad probe")
		g.WithWriteLock(func() {
			if err := effects.GoadAndScheduleClear(effects.NewContext(g, item), []uuid.UUID{victim}); err != nil {
				t.Fatal(err)
			}
		})
	}
	goad(first, bear)
	goad(second, wolf)
	if n := len(g.DelayedTriggers); n != 2 {
		t.Fatalf("%d delayed triggers, want the two goad ends", n)
	}

	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	for i := 0; i < 8 && len(g.PendingTriggers) > 0; i++ {
		if effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder) != nil {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if c := effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder); c != nil {
		t.Fatalf("asked to order %d goad-ends triggers: %q", len(c.TriggerOrderIDs), c.TriggerOrderWhy)
	}
	ends := 0
	for _, it := range g.StackMeta {
		if it.EndsOnlyExpiredGoads() {
			ends++
		}
	}
	if ends != 2 {
		t.Errorf("%d goad-ends triggers on the stack, want both", ends)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if (c.InstanceID == bear || c.InstanceID == wolf) && len(c.Goads) != 0 {
			t.Errorf("%s is still goaded: %+v", c.Name, c.Goads)
		}
	}
}

// #8574: a goad-ends trigger beside one other upkeep trigger, even a
// closure the check can't describe (Veiled Ascension's "you may cloak
// the top card of your library"), gives the same game in either order:
// the goad item does nothing wherever it resolves. In the trig84 audit
// that batch asked 7 times in two games. Two closures beside it still
// ask.
func TestGoadEndsBesideOneUndescribedUpkeepTriggerIsNotAskedAbout(t *testing.T) {
	for _, tc := range []struct {
		names []string
		ask   bool
	}{
		{[]string{"Veiled Ascension"}, false},
		{[]string{"Veiled Ascension", "Cemetery Tampering"}, true},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		if g.Turn.ActiveSeat != 0 {
			t.Fatalf("active seat %d, want 0", g.Turn.ActiveSeat)
		}
		src := effectstest.PushBattlefieldCreature(g, me.ID)
		wall := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Keywords: []string{"defender"}})
		for _, name := range tc.names {
			pushByName(t, g, me, name, "Enchantment")
		}
		var card game.Card
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == src {
				card = c
			}
		}
		item := game.NewTriggeredItem(&card, "goad probe")
		g.WithWriteLock(func() {
			if err := effects.GoadAndScheduleClear(effects.NewContext(g, item), []uuid.UUID{wall}); err != nil {
				t.Fatal(err)
			}
		})

		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		var asked *game.PendingChoice
		for i := 0; i < 8 && len(g.PendingTriggers) > 0; i++ {
			if asked = effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder); asked != nil {
				break
			}
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		if asked == nil {
			asked = effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder)
		}
		if got := asked != nil; got != tc.ask {
			why := ""
			if asked != nil {
				why = asked.TriggerOrderWhy
			}
			t.Errorf("%v beside a goad end: asked %v, want %v (%q)", tc.names, got, tc.ask, why)
		}
		if !tc.ask {
			ends, others := 0, 0
			for _, it := range g.StackMeta {
				if it.EndsOnlyExpiredGoads() {
					ends++
				} else {
					others++
				}
			}
			if ends != 1 || others != 1 {
				t.Errorf("%v: stack holds %d goad ends and %d others, want 1 and 1", tc.names, ends, others)
			}
		}
	}
}
