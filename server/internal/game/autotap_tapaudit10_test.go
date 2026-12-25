package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit10_test.go — tapaudit10, #7189. #6834's retry asks the costed
// planner for a plan with every Keep and dear candidate left out, and
// takes it whenever it funds the cost. The costed planner always books at
// least one costed ability, so on a board whose only costed sources are
// filter lands (Surveillance Room: {1}, {T}: one mana of any colour) it
// funds a filter it does not need and taps one more land than a plain
// plan does. SP//dr, Piloted by Peni {3}{W}{U} (an artifact spell) first
// planned Fabrication Foundry's artifact-only {W}, a Keep source; the
// retry then paid two Islands, a Plains, Abandoned Campground and both
// Rooms, one Room filtering the Campground's mana, where the Islands, the
// Plains and both Rooms' {C} pay and the Campground stays untapped (seed
// 42322, turn 7).

const (
	testTA10Room    = "test-ta10-surveillance-room"
	testTA10WU      = "test-ta10-wu-dual"
	testTA10Island  = "test-ta10-island"
	testTA10Plains  = "test-ta10-plains"
	testTA10Foundry = "test-ta10-fabrication-foundry"
)

// ta10RoomTable is a game at seat 0's precombat main with the filed
// board's mana: Abandoned Campground, two Islands, a Plains, two
// Surveillance Rooms and, when foundry is set, Fabrication Foundry. It
// returns the Campground and the Foundry (uuid.Nil without it).
func ta10RoomTable(t *testing.T, foundry bool) (*Game, *Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA10Room:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"},
			}
		case testTA10WU:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"}}
		case testTA10Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTA10Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTA10Foundry:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W} (artifact spells only)",
				Restrictions: []string{ManaRestrictCast, ManaRestrictType("Artifact")}}}
		}
		return nil
	})
	// The Foundry's other ability makes it a utility permanent (Keep).
	stubActivatedFor(t, testTA10Foundry, ActivatedAbilityShape{
		Label:  "{2}{W}, {T}, Exile artifacts: Return target artifact card.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	})
	g, p := restrictedBoard(t)
	camp := pushBattlefieldForTest(g, p.ID, "Abandoned Campground", "Land", testTA10WU)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA10Island)
	var fid uuid.UUID
	if foundry {
		fid = pushBattlefieldForTest(g, p.ID, "Fabrication Foundry", "Artifact", testTA10Foundry)
	}
	pushBattlefieldForTest(g, p.ID, "Surveillance Room", "Land", testTA10Room)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTA10Plains)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA10Island)
	pushBattlefieldForTest(g, p.ID, "Surveillance Room", "Land", testTA10Room)
	pushHandSpell(p, "Bilbo's Gambit", "Instant", "{1}{W}")
	pushHandSpell(p, "Malamet War Scribe", "Creature — Jackal Warrior", "{3}{W}{W}")
	pushHandSpell(p, "No More Lies", "Instant", "{W}{U}")
	return g, p, camp, fid
}

// The board as filed: no filter is funded, the Campground stays
// untapped, and nothing floats.
//
// tap38 (#8018): the Foundry pays. The plain plan of two Islands, a
// Plains and both Rooms' {C} leaves the Campground beside the Foundry,
// whose {W} is for artifact spells only, so Bilbo's Gambit {1}{W} and No
// More Lies {W}{U} are both stranded. The Foundry's {W} pays the artifact
// spell itself, and an Island and the Campground stay for either held
// card. Held cards rank above Keep sources (#6857), and tapaudit10's plain
// plan is now weighed for them as tap32 weighed the costed one (#7815).
func TestAutoTapFilterLandsNotFundedWhenPlainLandsPay(t *testing.T) {
	g, p, camp, _ := ta10RoomTable(t, true)
	if _, err := tryAutoCast(g, p, "SP//dr, Piloted by Peni", "Legendary Artifact Creature — Spider Hero", "{3}{W}{U}"); err != nil {
		t.Fatalf("auto-tapped {3}{W}{U}: %v", err)
	}
	if tappedForDearTest(g, camp) {
		t.Error("Abandoned Campground was tapped: two Islands, a Plains and both Rooms' {C} pay {3}{W}{U}")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	for _, held := range []string{"{1}{W}", "{W}{U}"} {
		cost, err := ParseCost(held)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := g.cloneLocked().AutoTapForCost(p.ID, cost, 0); !ok {
			t.Errorf("held %s is not payable after the payment: the Foundry's artifact-only {W} pays the artifact spell", held)
		}
	}
}

// The guard: without the Foundry, no Keep source is in the first plan and
// it pays as before, with the Campground untapped.
func TestAutoTapFilterLandsWithNoKeepSourcePayAsBefore(t *testing.T) {
	g, p, camp, _ := ta10RoomTable(t, false)
	if _, err := tryAutoCast(g, p, "SP//dr, Piloted by Peni", "Legendary Artifact Creature — Spider Hero", "{3}{W}{U}"); err != nil {
		t.Fatalf("auto-tapped {3}{W}{U}: %v", err)
	}
	if tappedForDearTest(g, camp) {
		t.Error("Abandoned Campground was tapped")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
