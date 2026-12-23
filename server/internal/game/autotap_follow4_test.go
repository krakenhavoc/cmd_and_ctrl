package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_follow4_test.go — follow4, the rest of #7248. tap15 (#7248's
// 49406 row) taught betterCostedLocked's climb to fund a second costed
// source in a plain one's place. On the 49506 and 49807 boards, replayed
// from tap14's audit snapshots, it now funds Darkwater Catacombs or
// Shadowblood Ridge, but of the two plain sources it could leave untapped
// it leaves the basic (an Island, a Swamp) and taps the dual (Watery
// Grave, Steam Vents): each plan leaves one mana to make, so the climb
// kept whichever it met first. As the generic recruit's order does
// (#2278), what stays untapped should make as many colours as it can.

const (
	testF4Island    = "test-f4-island"
	testF4Swamp     = "test-f4-swamp"
	testF4Vents     = "test-f4-steam-vents"
	testF4Grave     = "test-f4-watery-grave"
	testF4Ridge     = "test-f4-shadowblood-ridge"
	testF4Catacombs = "test-f4-darkwater-catacombs"
	testF4Aqueduct  = "test-f4-dimir-aqueduct"
	testF4Dimir     = "test-f4-dimir-signet"
)

func follow4Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testF4Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testF4Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testF4Vents:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}"}}
		case testF4Grave:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testF4Aqueduct:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}{B}", Label: "Add {U}{B}"}}
		case testF4Ridge:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{B/R}", Produced: "{B|R}{B|R}", Label: "{B/R}, {T}: Add {B}{B}, {B}{R}, or {R}{R}"}}
		case testF4Catacombs:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testF4Dimir:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		}
		return nil
	})
	return g, p
}

// #7248, seed 49807 r9 (the snapshot's untapped sources): Nightshade
// Schemers {4}{B}. Shadowblood Ridge pays in Steam Vents' place, and the
// Vents ({U} or {R}) stay untapped, not a Swamp.
func TestAutoTapLeavesSteamVentsNotASwampBesideAFundedRidge(t *testing.T) {
	g, p := follow4Table(t)
	vents := pushBattlefieldForTest(g, p.ID, "Steam Vents", "Land — Island Mountain", testF4Vents)
	signet := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testF4Dimir)
	ridge := pushBattlefieldForTest(g, p.ID, "Shadowblood Ridge", "Land", testF4Ridge)
	s1 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testF4Swamp)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testF4Island)
	s2 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testF4Swamp)

	if err := castAutoTapped(g, p, "{4}{B}"); err != nil {
		t.Fatalf("auto-tapped {4}{B}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Swamp 1": s1, "Swamp 2": s2, "Shadowblood Ridge": ridge, "Dimir Signet": signet},
		map[string]uuid.UUID{"Steam Vents": vents})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// #7248's done-when, seed 49506 r11 (the snapshot's untapped sources):
// Pitiless Plunderer {3}{B}, which cost {5}{B} there (the replay spends
// six mana: an opponent's tax). Darkwater Catacombs pays in Watery
// Grave's place and the Grave ({U} or {B}) stays untapped, not the Island.
func TestAutoTapLeavesWateryGraveNotAnIslandBesideFundedCatacombs(t *testing.T) {
	g, p := follow4Table(t)
	signet := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testF4Dimir)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testF4Grave)
	aqueduct := pushBattlefieldForTest(g, p.ID, "Dimir Aqueduct", "Land", testF4Aqueduct)
	catacombs := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testF4Catacombs)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testF4Island)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testF4Swamp)

	if err := castAutoTapped(g, p, "{5}{B}"); err != nil {
		t.Fatalf("auto-tapped {5}{B}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Swamp": swamp, "Dimir Aqueduct": aqueduct, "Darkwater Catacombs": catacombs, "Dimir Signet": signet},
		map[string]uuid.UUID{"Watery Grave": grave})
}

// Guard (#7248's done-when): a held Instant {B} is payable only if a
// Swamp stays untapped, so the held-card score, which outranks the colour
// tie-break, leaves a Swamp and taps Steam Vents.
func TestAutoTapLeavesTheSwampAHeldCardNeedsOverSteamVents(t *testing.T) {
	g, p := follow4Table(t)
	vents := pushBattlefieldForTest(g, p.ID, "Steam Vents", "Land — Island Mountain", testF4Vents)
	pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testF4Dimir)
	ridge := pushBattlefieldForTest(g, p.ID, "Shadowblood Ridge", "Land", testF4Ridge)
	s1 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testF4Swamp)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testF4Island)
	s2 := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testF4Swamp)
	pushTypedCardToHandWithCost(p, "Held {B}", "Instant", "{B}")

	if err := castAutoTapped(g, p, "{4}{B}"); err != nil {
		t.Fatalf("auto-tapped {4}{B}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Steam Vents": vents, "Shadowblood Ridge": ridge}, nil)
	if tappedForTest(g, s1) && tappedForTest(g, s2) {
		t.Error("both Swamps tapped; the held {B} needs one")
	}
}
