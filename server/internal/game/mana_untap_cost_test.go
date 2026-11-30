package game

import (
	"errors"
	"testing"
)

// mana_untap_cost_test.go — #5458 (S82): the untap symbol {Q} in a mana
// ability's cost, Pili-Pala's "{2}, {Q}: Add one mana of any color."
//
//	107.6. The untap symbol is {Q}. The untap symbol in an activation
//	       cost means "Untap this permanent." A permanent that's already
//	       untapped can't be untapped again to pay the cost. ...
//	302.6. A creature's activated ability with the tap symbol or the
//	       untap symbol in its activation cost can't be activated unless
//	       the creature has been under its controller's control
//	       continuously since their most recent turn began. ...

const testUntapManaOracle = "test-s82-untap-mana"

func untapManaHook(oracleID string) []ManaAbilityShape {
	if oracleID == testUntapManaOracle {
		return []ManaAbilityShape{{UntapCost: true, ManaCost: "{2}", Produced: "{W|U|B|R|G}", Label: "{2}, {Q}: Add one mana of any color."}}
	}
	return nil
}

func untapManaTable(t *testing.T) (*Game, *Player, *Card) {
	t.Helper()
	withCatalogHook(t, untapManaHook)
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushBattlefieldForTest(g, me.ID, "Test Scarecrow", "Artifact Creature — Scarecrow", testUntapManaOracle)
	return g, me, findBattlefieldCard(g, id)
}

// A tapped source pays {2} and untaps; the colour is the activator's.
func TestManaUntapCostUntapsTheTappedSource(t *testing.T) {
	g, me, c := untapManaTable(t)
	c.Tapped = true
	c.SummonedThisTurn = false
	floatMana(me, "CC")
	if err := g.ActivateManaAbility(me.ID, c.InstanceID, 0, ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("activate tapped: %v", err)
	}
	if findBattlefieldCard(g, c.InstanceID).Tapped {
		t.Error("{Q} did not untap the source")
	}
	if me.ManaPool.CountColor("G") != 1 || me.ManaPool.Total() != 1 {
		t.Errorf("pool = %v, want {2} spent and one {G}", me.ManaPool)
	}
}

// CR 107.6: an untapped source can't pay {Q}; CR 302.6: nor can a
// summoning-sick creature. Nothing is paid either way.
func TestManaUntapCostRefusals(t *testing.T) {
	g, me, c := untapManaTable(t)
	c.SummonedThisTurn = false
	floatMana(me, "CC")
	if err := g.ActivateManaAbility(me.ID, c.InstanceID, 0, ManaAbilityParams{Colors: []string{"G"}}); !errors.Is(err, ErrNotTapped) {
		t.Errorf("untapped source: err = %v, want ErrNotTapped", err)
	}
	c.Tapped = true
	c.SummonedThisTurn = true
	if err := g.ActivateManaAbility(me.ID, c.InstanceID, 0, ManaAbilityParams{Colors: []string{"G"}}); !errors.Is(err, ErrSummoningSick) {
		t.Errorf("summoning-sick source: err = %v, want ErrSummoningSick", err)
	}
	if me.ManaPool.Total() != 2 || !findBattlefieldCard(g, c.InstanceID).Tapped {
		t.Error("a refused activation paid something")
	}
}

// The auto-tapper never plans a {Q} row: the source would have to be
// tapped first.
func TestManaUntapCostIsNeverAutoTapped(t *testing.T) {
	g, me, c := untapManaTable(t)
	c.Tapped = true
	c.SummonedThisTurn = false
	floatMana(me, "CC")
	if plan, ok := g.AutoTapForCost(me.ID, costFor(t, "{G}"), 0); ok {
		t.Errorf("{G} planned on a {Q} row: %v", plan)
	}
}
