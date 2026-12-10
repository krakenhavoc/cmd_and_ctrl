package game

import (
	"testing"

	"github.com/google/uuid"
)

// S10-01 (#6479): a card's own all-zones record applies to the card in a
// hand and on the stack, renames it for every name check, and stops when the
// card has lost its abilities; a battlefield permanent is the layer pass's.
func TestAllZonesSelfAppliesOffTheBattlefield(t *testing.T) {
	const key = "00000000-0000-4000-8000-0000000a2501"
	IndexAllZonesSelf(key, &AllZonesSelf{Text: "test", Name: "Other Name", Keywords: []string{"flying"}, SetsPT: true, Power: 5, Toughness: 6})
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	c := Card{InstanceID: uuid.New(), Name: "Test Card", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, OracleID: key, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(c)
	got := me.Hand.Cards[me.Hand.Size()-1]
	eff := got.Effective()
	if eff.Name != "Other Name" || eff.Power != 5 || eff.Toughness != 6 || !HasKeyword(&got, "flying") {
		t.Fatalf("in hand: %q %d/%d flying=%v", eff.Name, eff.Power, eff.Toughness, HasKeyword(&got, "flying"))
	}
	if !HasName(got, "Other Name") || HasName(got, "Test Card") {
		t.Fatalf("names %v", NamesOf(got))
	}
	got.Perpetual = append(got.Perpetual, PerpetualMod{Mod: Mod{Kind: ModLoseAllAbilities}, Timestamp: 1})
	if eff := got.Effective(); eff.Name != "Test Card" || eff.Power != 1 {
		t.Fatalf("after losing all abilities: %q %d", eff.Name, eff.Power)
	}
	// A permanent (its entry timestamp set) is not the off-battlefield
	// fold's: its record is the layer pass's statics.
	perm := got
	perm.Perpetual = nil
	perm.EnteredBattlefieldAt = 7
	if allZonesSelfOff(&perm) != nil {
		t.Fatal("the off-battlefield record applied to a permanent")
	}
}

// The condition reads the card's intensity.
func TestAllZonesSelfHoldsOnIntensity(t *testing.T) {
	s := &AllZonesSelf{MinIntensity: 3}
	c := Card{}
	if s.Holds(&c) {
		t.Fatal("a card with no intensity holds a minimum of 3")
	}
	if !(&AllZonesSelf{}).Holds(&c) {
		t.Fatal("no condition does not hold")
	}
}
