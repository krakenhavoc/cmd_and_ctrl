package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap13_test.go — tap13: three boards from tapaudit11 (#3615)
// where the costed planner's plan funds a Signet from the wrong source.
//
//   - #7222: Archwing Dragon {2}{R}{R} started an Izzet Signet chain from
//     an Island where Sulfurous Springs' {C} into Darkwater Catacombs
//     starts it, leaving the Island and Hallowed Fountain for Distinguished
//     Conjurer {1}{W} (seed 45011, rounds 9–12).
//   - #7223: Breya {W}{U}{B}{R} funded an Izzet Signet from a Talisman's
//     {C} and floated Azorius Chancery's spare {U} (seed 45016, round 4).
//   - #7230: Faerie Trickery {1}{U}{U} tapped Sol Ring and floated a {C}
//     where an Island into Darkwater Catacombs pays exactly (seed 45702,
//     round 6).

const (
	testTap13Island    = "test-tap13-island"
	testTap13Fountain  = "test-tap13-hallowed-fountain"
	testTap13Grave     = "test-tap13-watery-grave"
	testTap13Catacombs = "test-tap13-darkwater-catacombs"
	testTap13Ridge     = "test-tap13-shadowblood-ridge"
	testTap13Springs   = "test-tap13-sulfurous-springs"
	testTap13Izzet     = "test-tap13-izzet-signet"
	testTap13Orzhov    = "test-tap13-orzhov-signet"
	testTap13Golgari   = "test-tap13-golgari-signet"
	testTap13Chancery  = "test-tap13-azorius-chancery"
	testTap13Hierarchy = "test-tap13-talisman-of-hierarchy"
	testTap13Creative  = "test-tap13-talisman-of-creativity"
	testTap13City      = "test-tap13-city-of-brass"
)

func tap13Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap13Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap13Fountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"}}
		case testTap13Grave:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testTap13Catacombs:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap13Ridge:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		case testTap13Springs:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap13Izzet:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
		case testTap13Orzhov:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{B}", Label: "{1}, {T}: Add {W}{B}"}}
		case testTap13Golgari:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{G}", Label: "{1}, {T}: Add {B}{G}"}}
		case testTap13Chancery:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}{U}", Label: "Add {W}{U}"}}
		case testTap13Hierarchy:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap13City:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTap13Creative:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
	return g, p
}

// #7222, the board as filed: Island, Izzet Signet, Shadowblood Ridge,
// Sulfurous Springs, Darkwater Catacombs and Hallowed Fountain pay
// Archwing Dragon {2}{R}{R}, with Distinguished Conjurer {1}{W} held.
// The Springs' {C} funds the Catacombs, whose {U} funds the Signet and
// whose {B} funds the Ridge; the Island and the Fountain stay for the
// Conjurer, and no life is paid.
func TestAutoTapStartsASignetChainFromAFilterLandForAHeldCard(t *testing.T) {
	g, p := tap13Table(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap13Island)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap13Izzet)
	ridge := pushBattlefieldForTest(g, p.ID, "Shadowblood Ridge", "Land", testTap13Ridge)
	springs := pushBattlefieldForTest(g, p.ID, "Sulfurous Springs", "Land", testTap13Springs)
	catacombs := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap13Catacombs)
	fountain := pushBattlefieldForTest(g, p.ID, "Hallowed Fountain", "Land — Plains Island", testTap13Fountain)
	pushHandSpell(p, "Distinguished Conjurer", "Creature — Human Wizard", "{1}{W}")
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Izzet Signet": izzet, "Shadowblood Ridge": ridge, "Sulfurous Springs": springs, "Darkwater Catacombs": catacombs},
		map[string]uuid.UUID{"Island": island, "Hallowed Fountain": fountain})
	if p.Life != life {
		t.Errorf("life %d → %d, want no life paid", life, p.Life)
	}
}

// #7222's guard: where the only chain that spares the held card's lands
// needs a painful coloured mana, no life is paid for the held card. City
// of Brass stands in for the Catacombs: the Springs' {C} funds the
// Signet, the Signet's {U} the Ridge, and the City's {R} (1 damage) would
// make the fourth mana and keep the Island and the Fountain. The Island
// starts the chain as before, and no life is paid.
func TestAutoTapPaysNoLifeToStartAChainForAHeldCard(t *testing.T) {
	g, p := tap13Table(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap13Island)
	pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap13Izzet)
	pushBattlefieldForTest(g, p.ID, "Shadowblood Ridge", "Land", testTap13Ridge)
	pushBattlefieldForTest(g, p.ID, "Sulfurous Springs", "Land", testTap13Springs)
	city := pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap13City)
	pushBattlefieldForTest(g, p.ID, "Hallowed Fountain", "Land — Plains Island", testTap13Fountain)
	pushHandSpell(p, "Distinguished Conjurer", "Creature — Human Wizard", "{1}{W}")
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{R}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}{R}: %v", err)
	}
	if p.Life != life {
		t.Errorf("life %d → %d, want no life paid", life, p.Life)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island},
		map[string]uuid.UUID{"City of Brass": city})
}

// #7223, the board as filed: Azorius Chancery, Watery Grave, Talisman of
// Hierarchy, Talisman of Creativity and Izzet Signet pay Breya
// {W}{U}{B}{R}. The Chancery's {U} funds the Signet, the Grave pays the
// {B}: three permanents pay exactly, both Talismans stay untapped and
// nothing floats.
func TestAutoTapFundsASignetFromABounceLandsSpareMana(t *testing.T) {
	g, p := tap13Table(t)
	chancery := pushBattlefieldForTest(g, p.ID, "Azorius Chancery", "Land", testTap13Chancery)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTap13Grave)
	hierarchy := pushBattlefieldForTest(g, p.ID, "Talisman of Hierarchy", "Artifact", testTap13Hierarchy)
	creative := pushBattlefieldForTest(g, p.ID, "Talisman of Creativity", "Artifact", testTap13Creative)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap13Izzet)
	pushHandSpell(p, "Eclipsed Merrow", "Creature — Merfolk", "{W/U}{W/U}{W/U}")
	pushHandSpell(p, "Sawblade Skinripper", "Creature — Human Assassin", "{1}{B}{R}")
	pushHandSpell(p, "Archwing Dragon", "Creature — Dragon", "{2}{R}{R}")
	life := p.Life

	if err := castAutoTapped(g, p, "{W}{U}{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {W}{U}{B}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Azorius Chancery": chancery, "Watery Grave": grave, "Izzet Signet": izzet},
		map[string]uuid.UUID{"Talisman of Hierarchy": hierarchy, "Talisman of Creativity": creative})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	if p.Life != life {
		t.Errorf("life %d → %d, want no life paid", life, p.Life)
	}
}

// #7230, the board as filed: Island, Watery Grave, Sol Ring, Orzhov
// Signet, Golgari Signet and Darkwater Catacombs pay Faerie Trickery
// {1}{U}{U}. The Island funds the Catacombs ({U}{B}) and the Grave pays
// the other {U}: nothing floats, and Sol Ring stays to fund both Signets.
func TestAutoTapFundsAFilterLandBeforeFloatingSolRing(t *testing.T) {
	g, p := tap13Table(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap13Island)
	grave := pushBattlefieldForTest(g, p.ID, "Watery Grave", "Land — Island Swamp", testTap13Grave)
	ring := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", solRingOracle)
	orzhov := pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", testTap13Orzhov)
	golgari := pushBattlefieldForTest(g, p.ID, "Golgari Signet", "Artifact", testTap13Golgari)
	catacombs := pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap13Catacombs)

	if err := castAutoTapped(g, p, "{1}{U}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Watery Grave": grave, "Darkwater Catacombs": catacombs},
		map[string]uuid.UUID{"Sol Ring": ring, "Orzhov Signet": orzhov, "Golgari Signet": golgari})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
