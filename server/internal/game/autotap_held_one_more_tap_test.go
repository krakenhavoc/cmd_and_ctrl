package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_one_more_tap_test.go — #7038, the owner's decision of
// 2026-12-22: the held-cards check may tap one source more than the first
// plan when that leaves more held cards payable and spends nothing dearer.

// oneMoreTapCatalog is the mana of this file's lands: one that makes
// {C}{C}, one that makes {C}{C}{C}, and one that makes any colour for 1
// life.
func oneMoreTapCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case "zz-two":
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
		case "zz-three":
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
		case "zz-pain":
			return []ManaAbilityShape{{TapCost: true, LifeCost: 1, Produced: "{G}", Label: "Pay 1 life: Add {G}"}}
		}
		return nil
	})
}

func tappedAmong(g *Game, ids ...uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if tappedForTest(g, id) {
			n++
		}
	}
	return n
}

// Seed 37304, r10: Stone Idol Generator {5} from two Forests, an Island,
// Shrine of the Forsaken Gods and Urza's Power Plant (each two mana under
// Forsaken Monument), with Eldritch Immunity {C} held.
func TestAutoTapTapsOneMoreLandToKeepAHeldCardPayable(t *testing.T) {
	g, p := heldTable(t)
	oneMoreTapCatalog(t)
	lands := []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""),
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""),
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", ""),
	}
	shrine := pushBattlefieldForTest(g, p.ID, "Shrine of the Forsaken Gods", "Land", "zz-two")
	plant := pushBattlefieldForTest(g, p.ID, "Urza's Power Plant", "Land — Urza's Power-Plant", "zz-two")
	pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")

	if err := castAutoTapped(g, p, "{5}"); err != nil {
		t.Fatalf("auto-tapped {5}: %v", err)
	}
	if got := tappedAmong(g, shrine, plant); got != 1 {
		t.Errorf("%d of the two {C}{C} lands tapped, want 1: Eldritch Immunity needs the other", got)
	}
	if got := tappedAmong(g, lands...); got != 3 {
		t.Errorf("%d of the Forests and the Island tapped, want all 3", got)
	}
}

func TestAutoTapOneMoreTapIsBounded(t *testing.T) {
	t.Run("not two more", func(t *testing.T) {
		g, p := heldTable(t)
		oneMoreTapCatalog(t)
		for i := 0; i < 4; i++ {
			pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		}
		big := pushBattlefieldForTest(g, p.ID, "Big Land", "Land", "zz-three")
		pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")
		if err := castAutoTapped(g, p, "{4}"); err != nil {
			t.Fatalf("auto-tapped {4}: %v", err)
		}
		if !tappedForTest(g, big) {
			t.Error("four Forests were tapped where the big land and one Forest pay: two more taps")
		}
	})
	t.Run("not for a point of life", func(t *testing.T) {
		g, p := heldTable(t)
		oneMoreTapCatalog(t)
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		pain := pushBattlefieldForTest(g, p.ID, "Pain Land", "Land", "zz-pain")
		two := pushBattlefieldForTest(g, p.ID, "Two Land", "Land", "zz-two")
		pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")
		if err := castAutoTapped(g, p, "{2}"); err != nil {
			t.Fatalf("auto-tapped {2}: %v", err)
		}
		if tappedForTest(g, pain) || !tappedForTest(g, two) {
			t.Error("a point of life was paid to keep the held card payable")
		}
	})
	t.Run("not to trade one held card for another", func(t *testing.T) {
		g, p := heldTable(t)
		oneMoreTapCatalog(t)
		a := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
		b := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
		two := pushBattlefieldForTest(g, p.ID, "Two Land", "Land", "zz-two")
		pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")
		pushHandSpell(p, "Giant Growth", "Instant", "{G}")
		if err := castAutoTapped(g, p, "{2}"); err != nil {
			t.Fatalf("auto-tapped {2}: %v", err)
		}
		// tap120 (#9947): the Forest stays for Giant Growth. Since the
		// judge reads the pool's {C} keep (#9822), the float step
		// (#8734) taps the Island beside the Two Land so the pool spends
		// the {U} and floats a {C}: Eldritch Immunity is castable this
		// step too, at one more tap. Neither card is traded away.
		if !tappedForTest(g, two) || tappedForTest(g, a) {
			t.Error("the Forest was tapped: Giant Growth traded for Eldritch Immunity")
		}
		if tappedForTest(g, b) && (p.ManaPool.Total() != 1 || p.ManaPool[0].Color != "C") {
			t.Errorf("the Island was tapped but the pool is %v, want one {C} floating for Eldritch Immunity", p.ManaPool)
		}
	})
}
