package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_sweep8_test.go — #7145, seed 135316 t8 (table 3, the Satya
// deck). Salvation Colossus {6}{W}{W} was paid with Talisman of
// Progress's painful {W} (1 damage) beside a Goldspan Treasure's two,
// while an untapped Plains that pays the same {W} was left out. #7032's
// shortening pass (fewerBesideDearLocked) dropped the first ordinary
// entry it could, the Plains, and never tried dropping the Talisman's
// painful {W}.

const testSweep8Talisman = "test-sweep8-talisman"

// sweep8Table is the board of seed 135316 t8 in its battlefield order:
// Mountain, Island, Plains, Talisman of Progress, Urza's Power Plant,
// Island, Mountain and a Treasure under Goldspan Dragon. Nine mana for
// an eight-mana cost.
func sweep8Table(t *testing.T) (g *Game, me *Player, plains, talisman, treasure uuid.UUID) {
	t.Helper()
	g = newActiveGame(t)
	toMainPhase(t, g)
	// The rider is the 1 damage, so the life total shows which of the
	// Talisman's abilities paid.
	rider := func(g *Game, controller, _ uuid.UUID) error {
		if p := g.playerByIDLocked(controller); p != nil {
			p.Life--
		}
		return nil
	}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testSweep8Talisman {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
	me = g.Seats[0]
	me.Life = 20
	pushLandFor(g, me, "Mountain", "Basic Land — Mountain")
	pushLandFor(g, me, "Island", "Basic Land — Island")
	plains = pushLandFor(g, me, "Plains", "Basic Land — Plains")
	talisman = pushBattlefieldForTest(g, me.ID, "Talisman of Progress", "Artifact", testSweep8Talisman)
	pushPlannerSource(g, me, "Urza's Power Plant", "Land — Urza's Power-Plant", "", tapAbility("{C}"))
	pushLandFor(g, me, "Island", "Basic Land — Island")
	pushLandFor(g, me, "Mountain", "Basic Land — Mountain")
	treasure = goldspanTreasure(g, me)
	return g, me, plains, talisman, treasure
}

func TestAutoTapPaysThePlainsNotATalismansLifeBesideAGoldspanTreasure(t *testing.T) {
	g, me, plains, talisman, treasure := sweep8Table(t)

	if err := castAutoTapped(g, me, "{6}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {6}{W}{W}: %v", err)
	}
	if me.Life != 20 {
		t.Errorf("life = %d, want 20: the Plains pays the {W} the Talisman's painful ability paid", me.Life)
	}
	if !isTapped(t, g, plains) {
		t.Error("the Plains was left untapped")
	}
	if isTapped(t, g, talisman) {
		t.Error("the Talisman was tapped where the Plains pays")
	}
	if findBattlefieldCard(g, treasure) != nil {
		t.Error("the Treasure was not spent: eight mana need it")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// Guard: with no Plains, {5}{W}{W}{W} needs the Talisman's painful {W}
// beside the Treasure's two, and it still pays.
func TestAutoTapStillPaysATalismansLifeWhenNoPlainSourcePays(t *testing.T) {
	g, me, plains, _, treasure := sweep8Table(t)
	removeFromBattlefield(g, plains)

	if err := castAutoTapped(g, me, "{5}{W}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {5}{W}{W}{W}: %v", err)
	}
	if me.Life != 19 {
		t.Errorf("life = %d, want 19: only the Talisman's painful ability makes the third {W}", me.Life)
	}
	if findBattlefieldCard(g, treasure) != nil {
		t.Error("the Treasure was not spent")
	}
}
