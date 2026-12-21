package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap10_pain_signet_test.go — #7093 (tapaudit8). The costed
// fallback's check (betterCostedLocked, #6988) counted mana left only for
// a plan that spends nothing dear, and asked whether the plan overshoots
// only when no source in it is dear. A painland's one coloured mana is
// dear (1 damage), so with Karplusan Forest in the plan the check never
// ran, and Sol Ring funded Gruul Signet and floated a {C} where a Mountain
// paid the Signet's {1} (Tribute to the World Tree {G}{G}{G}, seed 38706).
// #7033 already lets the held cards' judge count mana left beside a dear
// source that makes one mana; the fallback's check now does the same.

const (
	testTap10Karplusan = "test-7093-karplusan-forest"
	testTap10Gruul     = "test-7093-gruul-signet"
)

func tap10Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap10Karplusan:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap10Gruul:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{G}", Label: "{1}, {T}: Add {R}{G}"}}
		}
		return nil
	})
	return g, p
}

// The board: a Forest, Karplusan Forest, Gruul Signet, Sol Ring and a
// Mountain pay {G}{G}{G}. Only the Signet's {G} makes the third green, so
// only a costed plan pays, and Karplusan Forest pays a {G} either way. The
// Mountain funds the Signet; Sol Ring's two stay untapped.
func TestAutoTapFundsASignetFromAMountainBesideAPainland(t *testing.T) {
	g, p := tap10Table(t)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	karplusan := pushBattlefieldForTest(g, p.ID, "Karplusan Forest", "Land", testTap10Karplusan)
	gruul := pushBattlefieldForTest(g, p.ID, "Gruul Signet", "Artifact", testTap10Gruul)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)

	if err := castAutoTapped(g, p, "{G}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {G}{G}{G}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Forest": forest, "Karplusan Forest": karplusan, "Gruul Signet": gruul, "Mountain": mountain},
		map[string]uuid.UUID{"Sol Ring": ring})
	if n := p.ManaPool.Total(); n != 1 {
		t.Errorf("pool = %v, want only the Signet's {R} floating", p.ManaPool)
	}
}

// The guard: no more life for it. A Forest, two Karplusan Forests, Gruul
// Signet and Sol Ring pay {G}{G}{G}, and the only other {1} for the Signet
// is the second painland's {C}. Its {C} is painless, so it may fund the
// Signet in Sol Ring's place, but never by paying a {G} with life: one
// painland pays one {G}, as before.
func TestAutoTapBesideAPainlandPaysNoMoreLifeToSpareSolRing(t *testing.T) {
	g, p := tap10Table(t)
	pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	pushBattlefieldForTest(g, p.ID, "Karplusan Forest", "Land", testTap10Karplusan)
	pushBattlefieldForTest(g, p.ID, "Karplusan Forest", "Land", testTap10Karplusan)
	pushBattlefieldForTest(g, p.ID, "Gruul Signet", "Artifact", testTap10Gruul)

	if err := castAutoTapped(g, p, "{G}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {G}{G}{G}: %v", err)
	}
	if n := p.ManaPool.Total(); n > 2 {
		t.Errorf("pool = %v, want at most the Signet's {R} and one {C}", p.ManaPool)
	}
}
