package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap11_chain_test.go — #7143. With every land tapped, no
// ordinary plan pays, and the costed fallback's shortest Signet chain
// cracked a Treasure where a longer chain paid without one: #6779's and
// #7030's retries ran only after an ordinary plan.

func tap11ChainHook(oracleID string) []ManaAbilityShape {
	switch oracleID {
	case "zz11-arcane": // Arcane Signet under a five-colour commander
		return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
	case "zz11-boros":
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{W}", Label: "{1}, {T}: Add {R}{W}"}}
	case "zz11-simic":
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
	case "zz11-dimir":
		return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
	}
	return nil
}

func tap11ChainTable(t *testing.T, sources ...string) (*Game, *Player, map[string]uuid.UUID) {
	t.Helper()
	g, p, _ := costedTable(t)
	withCatalogHook(t, tap11ChainHook)
	ids := map[string]uuid.UUID{}
	for _, s := range sources {
		ids[s] = pushBattlefieldForTest(g, p.ID, s, "Artifact", s)
	}
	return g, p, ids
}

// Seed 135309 r8: Teval, Arbiter of Virtue {1}{B}{G}{U}. Arcane Signet's
// one funds Boros Signet, whose {R}{W} fund Simic and Dimir Signets, and
// their {G}{U}{U}{B} pay the cost exactly.
func TestAutoTapChainsASignetBeforeCrackingATreasure(t *testing.T) {
	g, p, ids := tap11ChainTable(t, "zz11-arcane", "zz11-boros", "zz11-simic", "zz11-dimir")
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{1}{B}{G}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{B}{G}{U}: %v", err)
	}
	if !g.Battlefield.Contains(treasure) {
		t.Error("the Treasure was cracked; the four Signets pay between them")
	}
	if !isTapped(t, g, ids["zz11-dimir"]) {
		t.Error("the Dimir Signet was not tapped")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// Seed 135308 r12: Beledros Witherbloom {4}{B}{G}, with Exotic Orchard,
// Reflecting Pool, three Signets and two Treasures. One Treasure is
// unavoidable; Simic Signet, funded by Boros Signet's spare mana, pays
// in the second one's place.
func TestAutoTapChainsASignetBeforeCrackingASecondTreasure(t *testing.T) {
	g, p, ids := tap11ChainTable(t, "zz11-boros", "zz11-simic")
	withCatalogHook(t, costedHook)
	ids["zz-orzhov"] = pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", "zz-orzhov")
	pushBattlefieldForTest(g, p.ID, "Exotic Orchard", "Land", "zz11-arcane")
	pushBattlefieldForTest(g, p.ID, "Reflecting Pool", "Land", "zz11-arcane")
	treasures := pushTreasures(g, p, 2)

	if err := castAutoTapped(g, p, "{4}{B}{G}"); err != nil {
		t.Fatalf("auto-tapped {4}{B}{G}: %v", err)
	}
	left := 0
	for _, tr := range treasures {
		if g.Battlefield.Contains(tr) {
			left++
		}
	}
	if left != 1 {
		t.Errorf("%d Treasures left, want 1: Simic Signet pays in the second one's place", left)
	}
	if !isTapped(t, g, ids["zz11-simic"]) {
		t.Error("the Simic Signet was not tapped")
	}
}

// Guard: when the Signets cannot pay between them (no {B} without the
// Dimir Signet), the Treasure still pays.
func TestAutoTapStillCracksATreasureNoSignetChainSpares(t *testing.T) {
	g, p, _ := tap11ChainTable(t, "zz11-arcane", "zz11-boros", "zz11-simic")
	treasure := pushTreasures(g, p, 1)[0]

	if err := castAutoTapped(g, p, "{1}{B}{G}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{B}{G}{U}: %v", err)
	}
	if g.Battlefield.Contains(treasure) {
		t.Error("the Treasure is still there; it was the only {B}")
	}
}
