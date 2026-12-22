package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit12_test.go — tapaudit12: the ordinary plan floats a
// bounce land's spare mana where a land funds a filter land exactly.
//
// Silent Submersible {U}{U} (seed 64501, round 6; four-seat cube table,
// ta11c-01-ub beside ta11c-12-brg and two precons) was paid with Simic
// Growth Chamber's {G}{U} and Watery Grave's {U}, floating the {G}. Watery
// Grave's {U} funds Sunken Ruins, whose {U}{U} pays it exactly, and Simic
// Growth Chamber's two mana stay for later. Nothing was stranded and no
// held card was at stake, so #6931's costed retry never ran.
//
// Fame {1}{R} (Claim // Fame's aftermath half, cast from the graveyard;
// seed 64407 r7, a four-seat cube table) with an {R} floating was paid
// with the pool and a Swamp beside an untapped Rakdos Signet. The pool's
// {R} funds the Signet, whose {B}{R} pays the spell, and the Swamp stays.
// The costed retry's plan funded the Signet from the Swamp and floated a
// mana, and its overshoot was measured against the whole cost, not what
// the pool leaves to pay, so the plan without the Swamp was never tried.

const (
	testTapaudit12Chamber = "test-tapaudit12-simic-growth-chamber"
	testTapaudit12Ruins   = "test-tapaudit12-sunken-ruins"
	testTapaudit12Grave   = "test-tapaudit12-watery-grave"
	testTapaudit12Forest  = "test-tapaudit12-forest"
	testTapaudit12Mire    = "test-tapaudit12-twilight-mire"
	testTapaudit12Island  = "test-tapaudit12-island"
	testTapaudit12Swamp   = "test-tapaudit12-swamp"
	testTapaudit12Rakdos  = "test-tapaudit12-rakdos-signet"
)

func tapaudit12Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTapaudit12Chamber:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{U}", Label: "Add {G}{U}"}}
		case testTapaudit12Ruins:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{U/B}", Produced: "{U|B}{U|B}", Label: "{U/B}, {T}: Add {U}{U}, {U}{B}, or {B}{B}"},
			}
		case testTapaudit12Mire:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{B/G}", Produced: "{B|G}{B|G}", Label: "{B/G}, {T}: Add {B}{B}, {B}{G}, or {G}{G}"},
			}
		case testTapaudit12Grave:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testTapaudit12Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTapaudit12Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTapaudit12Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTapaudit12Rakdos:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		}
		return nil
	})
	return g, p
}

// The 64501 board: Watery Grave funds Sunken Ruins, nothing floats, and
// Simic Growth Chamber stays untapped.
func TestAutoTapFundsAFilterLandRatherThanFloatABounceLandsSpare(t *testing.T) {
	g, p := tapaudit12Table(t)
	chamber := pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testTapaudit12Chamber)
	ruins := pushBattlefieldForTest(g, p.ID, "Sunken Ruins", "Land", testTapaudit12Ruins)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTapaudit12Forest)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTapaudit12Grave)
	mire := pushBattlefieldForTest(g, p.ID, "Twilight Mire", "Land", testTapaudit12Mire)

	if err := castAutoTapped(g, p, "{U}{U}"); err != nil {
		t.Fatalf("auto-tapped {U}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Watery Grave": grave, "Sunken Ruins": ruins},
		map[string]uuid.UUID{"Simic Growth Chamber": chamber, "Forest": forest, "Twilight Mire": mire})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Guard: where a plain plan pays in full (an Island beside Watery Grave),
// the plain plan stands and no filter land is funded.
func TestAutoTapKeepsAPlainPlanThatFloatsNothingBesideAFilterLand(t *testing.T) {
	g, p := tapaudit12Table(t)
	chamber := pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testTapaudit12Chamber)
	ruins := pushBattlefieldForTest(g, p.ID, "Sunken Ruins", "Land", testTapaudit12Ruins)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTapaudit12Island)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTapaudit12Grave)

	if err := castAutoTapped(g, p, "{U}{U}"); err != nil {
		t.Fatalf("auto-tapped {U}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Watery Grave": grave},
		map[string]uuid.UUID{"Simic Growth Chamber": chamber, "Sunken Ruins": ruins})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Guard: where the bounce land's spare is the only way (no land to fund
// the filter land but the bounce land itself), the bounce land pays and
// its spare floats.
func TestAutoTapFloatsABounceLandsSpareWhenNothingElseFundsTheFilter(t *testing.T) {
	g, p := tapaudit12Table(t)
	chamber := pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testTapaudit12Chamber)
	ruins := pushBattlefieldForTest(g, p.ID, "Sunken Ruins", "Land", testTapaudit12Ruins)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTapaudit12Forest)

	if err := castAutoTapped(g, p, "{G}{U}"); err != nil {
		t.Fatalf("auto-tapped {G}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Simic Growth Chamber": chamber},
		map[string]uuid.UUID{"Sunken Ruins": ruins, "Forest": forest})
}

// The 64407 board: the floating {R} funds Rakdos Signet, whose {B}{R}
// pays Fame {1}{R}; the Swamp stays untapped and nothing floats.
func TestAutoTapFundsASignetFromTheFloatingPoolRatherThanTapALand(t *testing.T) {
	g, p := tapaudit12Table(t)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTapaudit12Swamp)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTapaudit12Rakdos)
	p.ManaPool.AddMana(ManaToken{Color: "R"})

	if err := castAutoTapped(g, p, "{1}{R}"); err != nil {
		t.Fatalf("auto-tapped {1}{R} with {R} floating: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Rakdos Signet": signet},
		map[string]uuid.UUID{"Swamp": swamp})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Guard: where the pool, the Swamp and the Signet are all needed ({2}{R}
// with an {R} floating), both are tapped.
func TestAutoTapTapsTheSwampIntoTheSignetWhenThePoolIsNotEnough(t *testing.T) {
	g, p := tapaudit12Table(t)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTapaudit12Swamp)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTapaudit12Rakdos)
	p.ManaPool.AddMana(ManaToken{Color: "R"})

	if err := castAutoTapped(g, p, "{2}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R} with {R} floating: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Rakdos Signet": signet, "Swamp": swamp},
		nil)
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
