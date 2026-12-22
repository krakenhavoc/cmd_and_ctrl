package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap14_float_test.go — #7240 and tap14's audit (4-seat cube tables, seed
// 49000 + 100 × table + game). Seacoast Drake {1}{U} (seed 49806 r2) was
// paid with Sol Ring funding Dimir Signet, floating a {C}, while a
// Mountain that funds the Signet exactly stayed untapped. The costed
// plan's climb (betterCostedLocked) left Sol Ring out, and the planner
// funded the Signet from Shivan Reef's {C} instead, which leaves no {U}
// for the held Veiled Apparition {1}{U}, so it scored worse and the
// climb stopped; with Sol Ring and every other plain candidate out
// (#7222's try) nothing funds the Signet. #7240 is the same miss on
// tapaudit11's boards: Nim Shambler {2}{B}{B} (seed 45904 r6) had Sol
// Ring fund Golgari Signet and float a {C} where Yavimaya Coast's {C}
// funds it.

const (
	testTap14Reef      = "test-tap14-shivan-reef"
	testTap14Signet    = "test-tap14f-dimir-signet"
	testTap14Mountain  = "test-tap14-mountain"
	testTap14Golgari   = "test-tap14-golgari-signet"
	testTap14Sanctuary = "test-tap14-selesnya-sanctuary"
	testTap14Coast     = "test-tap14-yavimaya-coast"
	testTap14RotFarm   = "test-tap14-golgari-rot-farm"
	testTap14Swamp     = "test-tap14-swamp"
	testTap14City2     = "test-tap14f-city-of-brass"
)

// tap14Pains counts the painful abilities a tap14 table's payment
// activated (each rider's call), since a test rider deals no damage.
var tap14Pains int

func tap14FloatTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	tap14Pains = 0
	rider := func(*Game, uuid.UUID, uuid.UUID) error { tap14Pains++; return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap14Reef:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap14Signet:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap14Mountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap14Golgari:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{G}", Label: "{1}, {T}: Add {B}{G}"}}
		case testTap14Sanctuary:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{W}", Label: "Add {G}{W}"}}
		case testTap14Coast:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{G|U}", Label: "Add {G} or {U}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap14Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap14City2:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTap14RotFarm:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}{G}", Label: "Add {B}{G}"}}
		}
		return solRingHook(oracleID)
	})
	return g, p
}

// The board as found: Shivan Reef, Sol Ring, Dimir Signet and a Mountain
// pay {1}{U} with Veiled Apparition {1}{U} held. The Mountain funds the
// Signet, whose {U}{B} pays in full: nothing floats, and Sol Ring and
// the Reef stay for the held card.
func TestAutoTapFundsASignetFromAMountainNotSolRing(t *testing.T) {
	g, p := tap14FloatTable(t)
	reef := pushBattlefieldForTest(g, p.ID, "Shivan Reef", "Land", testTap14Reef)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	signet := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap14Signet)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap14Mountain)
	pushHandSpell(p, "Veiled Apparition", "Enchantment", "{1}{U}")
	pushHandSpell(p, "Big Score", "Instant", "{3}{R}")
	pushHandSpell(p, "Dralnu, Lich Lord", "Legendary Creature — Zombie Wizard", "{3}{U}{B}")
	pushHandSpell(p, "Ant-Man, Elusive Avenger", "Legendary Creature — Human Hero", "{1}{U}{R}")

	if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Dimir Signet": signet, "Mountain": mountain},
		map[string]uuid.UUID{"Sol Ring": ring, "Shivan Reef": reef})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want 0", n)
	}
	if tap14Pains != 0 {
		t.Errorf("%d painful abilities activated, want 0", tap14Pains)
	}
}

// The guard: with no Mountain, the Reef's {C} funds the Signet (Sol Ring
// would float a {C}), and Sol Ring stays for the held card's {1}.
func TestAutoTapFundsASignetFromAPainlandsColorlessWithoutAMountain(t *testing.T) {
	g, p := tap14FloatTable(t)
	reef := pushBattlefieldForTest(g, p.ID, "Shivan Reef", "Land", testTap14Reef)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	signet := pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap14Signet)
	pushHandSpell(p, "Veiled Apparition", "Enchantment", "{1}{U}")

	if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Dimir Signet": signet, "Shivan Reef": reef},
		map[string]uuid.UUID{"Sol Ring": ring})
}

// #7240, the Nim Shambler board (seed 45904 r6): Sol Ring, Golgari
// Signet, Selesnya Sanctuary, Yavimaya Coast and Golgari Rot Farm pay
// {2}{B}{B}, with Kavu Glider {2}{R} and Cosi's Ravager {3}{R} held. The
// Coast's {C} funds the Signet, whose {B}{G} and the Rot Farm's pay in
// full: Sol Ring and the Sanctuary stay untapped, nothing floats, and the
// Coast's painful colours are not used.
func TestAutoTapFundsASignetFromAPainlandsColorlessNotSolRing(t *testing.T) {
	g, p := tap14FloatTable(t)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	golgari := pushBattlefieldForTest(g, p.ID, "Golgari Signet", "Artifact", testTap14Golgari)
	sanctuary := pushBattlefieldForTest(g, p.ID, "Selesnya Sanctuary", "Land", testTap14Sanctuary)
	coast := pushBattlefieldForTest(g, p.ID, "Yavimaya Coast", "Land", testTap14Coast)
	farm := pushBattlefieldForTest(g, p.ID, "Golgari Rot Farm", "Land", testTap14RotFarm)
	pushHandSpell(p, "Kavu Glider", "Creature — Kavu", "{2}{R}")
	pushHandSpell(p, "Cosi's Ravager", "Creature — Elemental", "{3}{R}")

	if err := castAutoTapped(g, p, "{2}{B}{B}"); err != nil {
		t.Fatalf("auto-tapped {2}{B}{B}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Golgari Signet": golgari, "Yavimaya Coast": coast, "Golgari Rot Farm": farm},
		map[string]uuid.UUID{"Sol Ring": ring, "Selesnya Sanctuary": sanctuary})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want 0", n)
	}
	if tap14Pains != 0 {
		t.Errorf("%d painful abilities activated, want 0: the Coast's {C} funds the Signet", tap14Pains)
	}
}

// #7240's guard: Sol Ring, Golgari Signet, City of Brass and a Swamp pay
// {1}{B}{B}. Sol Ring funding the Signet floats a {C}; only City of
// Brass's mana funds it exactly, for a point of life. No life is paid
// to stop the float: Sol Ring funds the Signet and City of Brass stays
// untapped.
func TestAutoTapFloatsSolRingsColorlessRatherThanPayCityOfBrassLife(t *testing.T) {
	g, p := tap14FloatTable(t)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	golgari := pushBattlefieldForTest(g, p.ID, "Golgari Signet", "Artifact", testTap14Golgari)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap14City2)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap14Swamp)

	if err := castAutoTapped(g, p, "{1}{B}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{B}{B}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Sol Ring": ring, "Golgari Signet": golgari, "Swamp": swamp},
		map[string]uuid.UUID{"City of Brass": city})
	if tap14Pains != 0 {
		t.Errorf("%d painful abilities activated, want 0", tap14Pains)
	}
}
