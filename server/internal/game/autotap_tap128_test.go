package game

import "testing"

// tap128: Arcane Signet, Talisman of Indulgence and a Treasure pay {R}{W}
// with the Signet's {W} and the Talisman's {R}, whichever pip is printed
// first. On develop {R}{W} cracks the Treasure and {W}{R} doesn't.
func TestAutoTapPaysAPointOfLifeBeforeATreasureWhateverThePipOrder(t *testing.T) {
	for _, cost := range []string{"{R}{W}", "{W}{R}", "{1}{R}{W}{B}"} {
		g, p := heldTable(t)
		pushBattlefieldForTest(g, p.ID, "Arcane Signet", "Artifact", testHeldSignet)
		tal := pushBattlefieldForTest(g, p.ID, "Talisman of Indulgence", "Artifact", testHeldTalisman)
		if cost == "{1}{R}{W}{B}" { // seed 1280012's board
			pushBattlefieldForTest(g, p.ID, "Wastes", "Basic Land — Wastes", "")
			pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
			pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
			pushHandSpell(p, "Terminate", "Instant", "{B}{R}")
		}
		tr := pushTreasures(g, p, 1)[0]
		spell := pushHandSpell(p, "Olivia, Opulent Outlaw", "Legendary Creature — Vampire Assassin", cost)
		castHeld(t, g, p, spell)
		if !onBattlefield(g, tr) || !tappedForTest(g, tal) {
			t.Errorf("%s: the Treasure was cracked where the Talisman's point of life pays", cost)
		}
	}
}

// The guard: with no painful source and nothing else that makes {W}, the
// Treasure still pays it; with a Mountain beside the Signet the Signet
// takes {W} and the Treasure is kept, whichever pip is printed first.
func TestAutoTapStillCracksATreasureNothingElsePays(t *testing.T) {
	g, p := heldTable(t)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	tr := pushTreasures(g, p, 1)[0]
	spell := pushHandSpell(p, "Olivia, Opulent Outlaw", "Legendary Creature — Vampire Assassin", "{R}{W}")
	castHeld(t, g, p, spell)
	if onBattlefield(g, tr) {
		t.Error("{R}{W} from a Mountain and a Treasure: the Treasure was kept and the cast unpaid")
	}
	for _, cost := range []string{"{R}{W}", "{W}{R}"} {
		g, p := heldTable(t)
		pushBattlefieldForTest(g, p.ID, "Arcane Signet", "Artifact", testHeldSignet)
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
		tr := pushTreasures(g, p, 1)[0]
		spell := pushHandSpell(p, "Olivia, Opulent Outlaw", "Legendary Creature — Vampire Assassin", cost)
		castHeld(t, g, p, spell)
		if !onBattlefield(g, tr) {
			t.Errorf("%s from Arcane Signet and a Mountain: the Treasure was cracked", cost)
		}
	}
}
