package game

import "testing"

// Powerstone (#1727): "can't be spent to cast a nonartifact spell" pays
// for an artifact spell, for an activation and for every other known
// payment that casts no spell (#8090), and for nothing else.
func TestNotNonartifactSpellRestriction(t *testing.T) {
	pool := ManaPool{{Color: "C", Restrictions: []string{ManaRestrictNotNonartifactSpell}}}
	cost, _ := ParseCost("{C}")

	artifactSpell := ManaSpendContext{Purpose: SpendPurposeCast, Types: []string{"Artifact", "Creature"}}
	activation := ManaSpendContext{Purpose: SpendPurposeActivate, Types: []string{"Creature"}}
	if !pool.CanPayFor(cost, 0, artifactSpell) {
		t.Error("Powerstone mana refused an artifact spell")
	}
	if !pool.CanPayFor(cost, 0, activation) {
		t.Error("Powerstone mana refused an activated ability")
	}
	if pool.CanPayFor(cost, 0, creatureSpendContext()) {
		t.Error("Powerstone mana paid for a nonartifact creature spell")
	}
	if pool.CanPayFor(cost, 0, instantSpendContext()) {
		t.Error("Powerstone mana paid for an instant")
	}
	if pool.CanPayFor(cost, 0, ManaSpendContext{}) {
		t.Error("an unknown purpose must refuse restricted mana")
	}
	for _, purpose := range []ManaSpendPurpose{SpendPurposeUnlock, SpendPurposeTurnFaceUp, SpendPurposeForetell, SpendPurposeCumulativeUpkeep} {
		if !pool.CanPayFor(cost, 0, ManaSpendContext{Purpose: purpose, Types: []string{"Creature"}}) {
			t.Errorf("Powerstone mana refused a %s payment, which casts no spell", purpose)
		}
	}
}

// Heartwood Crafter (#2811, #8090): "can't be spent to cast spells from
// your hand" pays a cumulative upkeep, as it pays the other non-cast
// payments.
func TestNotFromHandRestrictionPaysACumulativeUpkeep(t *testing.T) {
	pool := ManaPool{{Color: "G", Restrictions: []string{ManaRestrictNotFromHand}}}
	cost, _ := ParseCost("{1}")
	for _, purpose := range []ManaSpendPurpose{SpendPurposeUnlock, SpendPurposeTurnFaceUp, SpendPurposeForetell, SpendPurposeCumulativeUpkeep} {
		if !pool.CanPayFor(cost, 0, ManaSpendContext{Purpose: purpose}) {
			t.Errorf("not-from-hand mana refused a %s payment", purpose)
		}
	}
	if pool.CanPayFor(cost, 0, ManaSpendContext{Purpose: SpendPurposeCast, CastFrom: ZoneHand}) {
		t.Error("not-from-hand mana paid for a cast from the hand")
	}
}
