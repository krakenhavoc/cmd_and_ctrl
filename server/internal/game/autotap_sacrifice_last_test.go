package game

import "testing"

// autotap_sacrifice_last_test.go — #7371. The planner reads a scaled
// source's output off the board as it stands (Gaea's Cradle: one {G}
// for each creature), and its plan may also sacrifice one of those
// creatures for mana (an Eldrazi Spawn). The executor re-reads the
// scaled output as it activates each source, in plan order, so a
// Spawn sacrificed before the Cradle tapped cost the Cradle a {G} and
// the cast came up one short (Breaker of Creation {6}{C}{C}, tapaudit16
// table a9, round 11). CR 601.2g lets the payer activate mana abilities
// in any order: the sources that sacrifice nothing go first.

func TestAutoTapTapsGaeasCradleBeforeSacrificingASpawnItCounts(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	cradle := pushIntrinsicPermanent(g, me, "Gaea's Cradle", "Legendary Land", scaledShape("{G}"), nil)
	pushIntrinsicPermanent(g, me, "Bear", "Creature — Bear", nil, nil)
	pushIntrinsicPermanent(g, me, "Bear", "Creature — Bear", nil, nil)
	spawn := pushSpawn(g, me)
	wastes := pushIntrinsicPermanent(g, me, "Wastes", "Basic Land", []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}, nil)

	if _, ok := g.AutoTapForCost(me.ID, costFor(t, "{C}{C}{G}{G}{G}"), 0); !ok {
		t.Fatal("planner: Wastes, the Spawn and a three-creature Cradle should pay {C}{C}{G}{G}{G}")
	}
	if err := castAutoTapped(g, me, "{C}{C}{G}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {C}{C}{G}{G}{G}: %v", err)
	}
	if !tappedForTest(g, cradle) || !tappedForTest(g, wastes) {
		t.Error("Gaea's Cradle and Wastes should both be tapped")
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == spawn {
			t.Error("the Eldrazi Spawn should have been sacrificed for its {C}")
		}
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want 0: %v", n, me.ManaPool)
	}
}

// Guard: a plan with nothing scaled still sacrifices the Spawn and pays.
func TestAutoTapStillSacrificesASpawnBesideAPlainLand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	pushSpawn(g, me)
	pushIntrinsicPermanent(g, me, "Wastes", "Basic Land", []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}, nil)
	if err := castAutoTapped(g, me, "{C}{C}"); err != nil {
		t.Fatalf("auto-tapped {C}{C}: %v", err)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want 0: %v", n, me.ManaPool)
	}
}
