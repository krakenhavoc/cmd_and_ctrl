package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit11_test.go — tapaudit11. A Signet and filter-land
// chain started from a basic where an untapped Odyssey filter land
// (Darkwater Catacombs, {1}, {T}: Add {U}{B}) could start it, which
// strands the held card the basic was paying for. Breya's deck, seed
// 45011 rounds 9-12: Archwing Dragon {2}{R}{R} was paid with an Island,
// Izzet Signet, Shadowblood Ridge and Sulfurous Springs, leaving
// Darkwater Catacombs and Hallowed Fountain, which cannot pay held
// Distinguished Conjurer's {1}{W}. Sulfurous Springs' {C} funds the
// Catacombs, whose {U} funds the Signet and whose {B} funds the Ridge:
// the Island and the Fountain stay untapped for the Conjurer.

const (
	testTA11Darkwater = "test-ta11-darkwater-catacombs"
	testTA11Fountain  = "test-ta11-hallowed-fountain"
	testTA11Ridge     = "test-ta11-shadowblood-ridge"
	testTA11Island    = "test-ta11-island"
	testTA11Springs   = "test-ta11-sulfurous-springs"
	testTA11Izzet     = "test-ta11-izzet-signet"
	testTA11PainOnly  = "test-ta11-pain-only"
	testTA11Chancery  = "test-ta11-azorius-chancery"
	testTA11Grave     = "test-ta11-watery-grave"
	testTA11Hierarchy = "test-ta11-talisman-of-hierarchy"
	testTA11Creative  = "test-ta11-talisman-of-creativity"
	testTA11SolRing   = "test-ta11-sol-ring"
	testTA11Orzhov    = "test-ta11-orzhov-signet"
	testTA11Golgari   = "test-ta11-golgari-signet"
)

func ta11Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA11Darkwater:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTA11Fountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"}}
		case testTA11Ridge:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{B/R}", Produced: "{B|R}{B|R}", Label: "{B/R}, {T}: Add {B}{B}, {B}{R}, or {R}{R}"},
			}
		case testTA11Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTA11Springs:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTA11PainOnly:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTA11Chancery:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}{U}", Label: "Add {W}{U}"}}
		case testTA11Grave:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testTA11Hierarchy:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTA11Creative:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTA11SolRing:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
		case testTA11Orzhov:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{B}", Label: "{1}, {T}: Add {W}{B}"}}
		case testTA11Golgari:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{G}", Label: "{1}, {T}: Add {B}{G}"}}
		case testTA11Izzet:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
		}
		return nil
	})
	return g, p
}

func TestAutoTapStartsAChainFromAFilterLandToKeepAHeldCard(t *testing.T) {
	g, p := ta11Table(t)
	darkwater := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTA11Darkwater)
	fountain := pushBattlefieldForTest(g, p.ID, "Hallowed Fountain", "Land — Plains Island", testTA11Fountain)
	pushBattlefieldForTest(g, p.ID, "Shadowblood Ridge", "Land", testTA11Ridge)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA11Island)
	pushBattlefieldForTest(g, p.ID, "Sulfurous Springs", "Land", testTA11Springs)
	pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTA11Izzet)
	pushHandSpell(p, "Eclipsed Merrow", "Creature — Merfolk", "{W/U}{W/U}{W/U}")
	pushHandSpell(p, "Distinguished Conjurer", "Creature — Human Wizard", "{1}{W}")
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Darkwater Catacombs": darkwater},
		map[string]uuid.UUID{"Island": island, "Hallowed Fountain": fountain})
	if p.Life != life {
		t.Errorf("life %d -> %d, want no damage", life, p.Life)
	}
}

// The guard: where the only chain that keeps the Island and the Fountain
// needs a painland's coloured mana (no {C} to start the Catacombs from),
// the held card does not buy the life: the plan that pays nothing taps
// the Island as before.
func TestAutoTapPaysNoLifeToStartAChainFromAFilterLand(t *testing.T) {
	g, p := ta11Table(t)
	pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTA11Darkwater)
	pushBattlefieldForTest(g, p.ID, "Hallowed Fountain", "Land — Plains Island", testTA11Fountain)
	pushBattlefieldForTest(g, p.ID, "Shadowblood Ridge", "Land", testTA11Ridge)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA11Island)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTA11PainOnly)
	pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTA11Izzet)
	pushHandSpell(p, "Distinguished Conjurer", "Creature — Human Wizard", "{1}{W}")
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	if p.Life != life {
		t.Errorf("life %d -> %d, want no damage", life, p.Life)
	}
}

// A Signet funded by a Talisman's {C} while the bounce land beside it
// makes a mana the cast does not need. Breya's deck, seed 45016 round 4:
// Breya, Etherium Shaper {W}{U}{B}{R} was paid with Azorius Chancery,
// Watery Grave, Izzet Signet and Talisman of Hierarchy's {C}, floating a
// {U}. The Chancery's {U} funds the Signet: three permanents pay exactly,
// and both Talismans stay untapped.
func TestAutoTapFundsASignetFromABounceLandsSpareMana(t *testing.T) {
	g, p := ta11Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA11Island)
	chancery := pushBattlefieldForTest(g, p.ID, "Azorius Chancery", "Land", testTA11Chancery)
	hierarchy := pushBattlefieldForTest(g, p.ID, "Talisman of Hierarchy", "Artifact", testTA11Hierarchy)
	creativity := pushBattlefieldForTest(g, p.ID, "Talisman of Creativity", "Artifact", testTA11Creative)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTA11Grave)
	signet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTA11Izzet)
	pushHandSpell(p, "Eclipsed Merrow", "Creature — Merfolk", "{W/U}{W/U}{W/U}")
	pushHandSpell(p, "Sawblade Skinripper", "Creature — Human Assassin", "{1}{B}{R}")
	pushHandSpell(p, "Archwing Dragon", "Creature — Dragon", "{2}{R}{R}")
	life := p.Life

	if err := castAutoTapped(g, p, "{W}{U}{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {W}{U}{B}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Azorius Chancery": chancery, "Watery Grave": grave, "Izzet Signet": signet},
		map[string]uuid.UUID{"Talisman of Hierarchy": hierarchy, "Talisman of Creativity": creativity})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	if p.Life != life {
		t.Errorf("life %d -> %d, want no damage", life, p.Life)
	}
}

// #6931's retry for a plan that strands a Signet took the costed
// planner's first plan unweighed. Atraxa's deck, seed 45702 round 6:
// Faerie Trickery {1}{U}{U} was paid with an Island, Watery Grave and Sol
// Ring, floating a {C} and stranding Orzhov Signet, Golgari Signet and
// Darkwater Catacombs. The retry's costed plan had Sol Ring fund Orzhov
// Signet and float more, so the first plan stood. The Island funds the
// Catacombs ({U}{B}) and the Grave makes the other {U}: Sol Ring stays
// untapped to fund both Signets.
func TestAutoTapFundsAFilterLandRatherThanFloatSolRingsMana(t *testing.T) {
	g, p := ta11Table(t)
	sol := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTA11SolRing)
	pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", testTA11Orzhov)
	darkwater := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTA11Darkwater)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTA11Grave)
	pushBattlefieldForTest(g, p.ID, "Golgari Signet", "Artifact", testTA11Golgari)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA11Island)

	if err := castAutoTapped(g, p, "{1}{U}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Darkwater Catacombs": darkwater, "Island": island, "Watery Grave": grave},
		map[string]uuid.UUID{"Sol Ring": sol})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
