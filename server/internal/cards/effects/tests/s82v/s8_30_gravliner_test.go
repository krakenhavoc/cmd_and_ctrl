package testss82v

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_gravliner_test.go — seam S8-30 (#6479): Monoist Gravliner's
// "whenever a creature stations this Spacecraft".

const s830Gravliner = "53463e9d-fd32-411c-8233-db4ea29427ff"

func TestS830GravlinerGivesTheStationingCreatureDeathtouchAndLifelinkPerpetually(t *testing.T) {
	g, me, ship, crew := effectstest.StationBoard(t, "Monoist Gravliner", "Artifact — Spacecraft", s830Gravliner, 3)
	effectstest.Station(t, g, me, ship, crew)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOnBattlefieldCard(g, ship, game.CounterCharge); got != 3 {
		t.Fatalf("charge counters %d, want 3", got)
	}
	for _, kw := range []string{"deathtouch", "lifelink"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, crew, kw) {
			t.Errorf("the stationing creature lacks %s", kw)
		}
	}
	if effectstest.HasKeywordOnBattlefield(t, g, ship, "flying") {
		t.Error("the Gravliner has flying below 6 charge counters")
	}
}

func TestS830GravlinerIgnoresAnotherSpacecraftsStation(t *testing.T) {
	g, me, _, crew := effectstest.StationBoard(t, "Monoist Gravliner", "Artifact — Spacecraft", s830Gravliner, 3)
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{Name: "Galvanizing Sawship", TypeLine: "Artifact — Spacecraft", OracleID: effectstest.GalvanizingSawshipOracle, Owner: me.ID, Controller: me.ID})
	effectstest.Station(t, g, me, other, crew)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasKeywordOnBattlefield(t, g, crew, "deathtouch") {
		t.Error("stationing another Spacecraft gave deathtouch")
	}
}

func TestS830GravlinerAtSixIsAFlyingDeathtouchLifelinkCreature(t *testing.T) {
	g, me, ship, crew := effectstest.StationBoard(t, "Monoist Gravliner", "Artifact — Spacecraft", s830Gravliner, 6)
	effectstest.Station(t, g, me, ship, crew)
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"flying", "deathtouch", "lifelink"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, ship, kw) {
			t.Errorf("the stationed Gravliner lacks %s", kw)
		}
	}
	if c := effectstest.LayeredCard(t, g, ship).Effective(); c.Power != 2 || c.Toughness != 3 {
		t.Errorf("the Gravliner is %d/%d, want 2/3", c.Power, c.Toughness)
	}
}

func TestS830GravlinerSecondStationOfTheTurnNamesItsOwnCreature(t *testing.T) {
	g, me, ship, crew := effectstest.StationBoard(t, "Monoist Gravliner", "Artifact — Spacecraft", s830Gravliner, 1)
	effectstest.Station(t, g, me, ship, crew)
	effectstest.PassPriorityAroundTable(t, g)
	second := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{Name: "Second Hand", TypeLine: "Creature — Human Pilot", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.Station(t, g, me, ship, second)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, second, "lifelink") {
		t.Error("the second stationing creature lacks lifelink")
	}
}
