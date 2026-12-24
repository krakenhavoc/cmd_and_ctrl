package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap24_abilities_test.go — tap24's turn audit: a payment
// picked between two equally good plans without asking whether an
// activated ability on the payer's own board could still be paid
// afterwards (heldAbilitiesFor).

const (
	testTap24Island = "test-tap24-island"
	testTap24Swamp  = "test-tap24-swamp"
	testTap24Plains = "test-tap24-plains"
	testTap24Dimir  = "test-tap24-dimir-signet"
	testTap24Prism  = "test-tap24-mana-prism"
)

func tap24Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap24Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap24Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap24Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTap24Dimir:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap24Prism:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"},
			}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// pushAbilityCreatureForTest puts a creature with one activated ability
// of this cost on the battlefield, past summoning sickness.
func pushAbilityCreatureForTest(g *Game, controller uuid.UUID, name string, cost AbilityCost) uuid.UUID {
	id := pushBattlefieldForTest(g, controller, name, "Creature — Human Knight", "")
	c := g.findCardByIDLocked(id)
	c.ActivatedAbilities = []ActivatedAbilityShape{{Label: name + "'s ability", Cost: cost}}
	return id
}

// 7620203 r10: Knight of Dawn's Light {1}{W} beside six Swamps, two
// Plains and Mana Prism, with Icatian Priest ({1}{W}{W}) on the board.
// The engine paid with Mana Prism's {C} and a Plains, which leaves one
// {W}: the Priest can't be activated. A Swamp in the Prism's place pays
// the same, and the Prism, funded by a Swamp, makes the Priest's second
// {W}.
func TestAutoTapLeavesManaPrismForIcatianPriestsSecondWhite(t *testing.T) {
	g, p := tap24Table(t)
	for i := 0; i < 6; i++ {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap24Swamp)
	}
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap24Plains)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap24Plains)
	prism := pushBattlefieldForTest(g, p.ID, "Mana Prism", "Artifact", testTap24Prism)
	pushAbilityCreatureForTest(g, p.ID, "Icatian Priest", AbilityCost{Mana: "{1}{W}{W}"})

	if err := castAutoTapped(g, p, "{1}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{W}: %v", err)
	}
	if tappedForTest(g, prism) {
		t.Errorf("Mana Prism was tapped for {C}; a Swamp pays the same and the Prism keeps Icatian Priest's {1}{W}{W} payable")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with no ability on the board, the payment is the one the
// engine already made, and still pays {1}{W} with nothing floating.
func TestAutoTapPaysAWhiteTwoBesideManaPrismWithNoAbilityAsBefore(t *testing.T) {
	g, p := tap24Table(t)
	for i := 0; i < 6; i++ {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap24Swamp)
	}
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap24Plains)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap24Plains)
	pushBattlefieldForTest(g, p.ID, "Mana Prism", "Artifact", testTap24Prism)

	if err := castAutoTapped(g, p, "{1}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{W}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// 7620002 r14: {1}{U}{B} from two Islands, two Swamps and Dimir Signet,
// with Knight of Dusk ({B}{B}) on the board. The engine tapped both
// Islands and a Swamp, leaving a Swamp and the Signet: {U}{B}, one {B}
// short of the Knight. An Island funding the Signet and the other Island
// pay the same and leave both Swamps.
func TestAutoTapLeavesBothSwampsForKnightOfDusk(t *testing.T) {
	g, p := tap24Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap24Island)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap24Island)
	a := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap24Swamp)
	b := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap24Swamp)
	pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap24Dimir)
	pushAbilityCreatureForTest(g, p.ID, "Knight of Dusk", AbilityCost{Mana: "{B}{B}"})

	if err := castAutoTapped(g, p, "{1}{U}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{B}: %v", err)
	}
	if tappedForTest(g, a) || tappedForTest(g, b) {
		t.Errorf("a Swamp was tapped; the Islands and Dimir Signet pay and both Swamps stay for Knight of Dusk's {B}{B}")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// An ability whose cost taps its own source counts only while that
// source is untapped, and the source pays nothing toward it: a tapped
// utility land's ability is not held, and a payment never taps the land
// whose {T} ability it is keeping.
func TestHeldAbilitiesSkipATappedSourceAndExcludeItsOwnTap(t *testing.T) {
	g, p := tap24Table(t)
	id := pushBattlefieldForTest(g, p.ID, "Desolate Lighthouse", "Land", "")
	c := g.findCardByIDLocked(id)
	c.ActivatedAbilities = []ActivatedAbilityShape{{Label: "loot", Cost: AbilityCost{Tap: true, Mana: "{1}{U}{R}"}}}
	held := heldAbilitiesFor(g, p.ID)
	if len(held) != 1 || held[0].tapSelf != id {
		t.Fatalf("held = %+v, want the Lighthouse's ability with its own {T}", held)
	}
	c.Tapped = true
	if held := heldAbilitiesFor(g, p.ID); len(held) != 0 {
		t.Errorf("held = %+v, want nothing for a tapped source", held)
	}
}
