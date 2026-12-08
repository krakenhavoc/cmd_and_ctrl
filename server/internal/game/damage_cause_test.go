package game

import "testing"

// damage_cause_test.go — S82 seam S10-20 (#6479): the fight and bite facts
// of an oracle text and the lethal-damage threshold Event.Lethal reads.

func TestOracleFactsFightsAndBites(t *testing.T) {
	for _, tc := range []struct {
		text         string
		fights, bite bool
	}{
		{"Target creature you control fights target creature you don't control.", true, false},
		{"Target creature you control deals damage equal to its power to target creature or planeswalker you don't control.", false, true},
		{"Target creature you control deals damage to any target equal to its power.", false, true},
		{"Up to two target creatures you control each deal damage equal to their power to another target creature.", false, true},
		{"Lightning Bolt deals 3 damage to any target.", false, false},
		// Reminder text is no instruction.
		{"Whenever this attacks, draw a card. (Biting is when a creature deals damage equal to its power to another creature.)", false, false},
	} {
		f := OracleFactsFromText(nil, tc.text, nil, false)
		if f.Fights != tc.fights || f.Bites != tc.bite {
			t.Errorf("%q: fights %v bites %v; want %v %v", tc.text, f.Fights, f.Bites, tc.fights, tc.bite)
		}
	}
}

func TestCreatureDamageIsLethal(t *testing.T) {
	c := &Card{Power: 2, Toughness: 4}
	if creatureDamageIsLethal(c, 3, false) || !creatureDamageIsLethal(c, 4, false) || !creatureDamageIsLethal(c, 5, false) {
		t.Error("lethal is at least the toughness (CR 120.6)")
	}
	c.DamageMarked = 1
	if !creatureDamageIsLethal(c, 3, false) {
		t.Error("marked damage counts toward lethal")
	}
	c.DamageMarked = 0
	if !creatureDamageIsLethal(c, 1, true) || creatureDamageIsLethal(c, 0, true) {
		t.Error("any nonzero deathtouch damage is lethal")
	}
}
