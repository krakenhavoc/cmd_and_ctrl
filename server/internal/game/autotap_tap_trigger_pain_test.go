package game

import (
	"testing"
)

// autotap_tap_trigger_pain_test.go — #6994's first half. City of Brass's
// damage rides its "whenever this land becomes tapped" trigger, not its
// mana ability, so the planner read a painless five-colour land and spent
// it beside a rock that made the colour for nothing (seed 36614, r9:
// Welcoming Vampire {2}{W} paid with City of Brass and two Islands while
// Fellwar Stone made the {W}). The row declares its damage
// (TriggeredAbility.TapSelfDamage) and the planner ranks it as pain.

const (
	testTapPainCity = "test-tap-trigger-city-of-brass"
	testTapPainRock = "test-tap-trigger-fellwar"
)

func tapTriggerPainTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g := newActiveGame(t)
	toMainPhase(t, g)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTapPainCity:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		case testTapPainRock:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		}
		return nil
	})
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		if id != testTapPainCity {
			return nil
		}
		return []TriggeredAbility{{
			Watches:       []EventKind{EventTapCard},
			TapSelfDamage: 1,
			AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
				return ev.CardID == source.InstanceID
			},
			Build: func(Event, *Card, Characteristic, *Game) *StackItem { return nil },
		}}
	})
	return g, g.Seats[0]
}

func TestAutoTapLeavesCityOfBrassWhenARockMakesTheColor(t *testing.T) {
	g, me := tapTriggerPainTable(t)
	city := pushBattlefieldForTest(g, me.ID, "City of Brass", "Land", testTapPainCity)
	rock := pushBattlefieldForTest(g, me.ID, "Fellwar Stone", "Artifact", testTapPainRock)
	pushUntappedLands(t, g, me, 2, "Basic Land — Island")

	plan, ok := g.AutoTapForCost(me.ID, costFor(t, "{2}{W}"), 0)
	if !ok {
		t.Fatal("{2}{W} unpayable")
	}
	if containsID(plan, city) {
		t.Errorf("plan %v taps City of Brass (1 damage) where the rock makes the {W}", plan)
	}
	if !containsID(plan, rock) {
		t.Errorf("plan %v leaves the rock", plan)
	}
}

// Guard: City of Brass still pays when nothing else makes the colour.
func TestAutoTapStillTapsCityOfBrassForAColorOnlyItMakes(t *testing.T) {
	g, me := tapTriggerPainTable(t)
	city := pushBattlefieldForTest(g, me.ID, "City of Brass", "Land", testTapPainCity)
	pushUntappedLands(t, g, me, 2, "Basic Land — Island")

	plan, ok := g.AutoTapForCost(me.ID, costFor(t, "{1}{R}"), 0)
	if !ok || !containsID(plan, city) {
		t.Fatalf("{1}{R}: ok=%v plan=%v, want City of Brass for the {R}", ok, plan)
	}
}
