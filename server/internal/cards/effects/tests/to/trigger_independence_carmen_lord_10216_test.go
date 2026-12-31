package teststo

import "testing"

// trigger_independence_carmen_lord_10216_test.go — #10216's Carmen row, as
// the trig176 audit's batch at 176100 T6 asked it: Carmen, Cruel
// Skymarcher's return (sized by Carmen's power) beside Clavileño, First of
// the Blessed making another attacking Vampire a Demon, with Merfolk
// Sovereign on the board. On develop it asked "What one of these triggers
// does can change Merfolk Sovereign's bonus": the lord's anthem was an open
// power/toughness static, so any write could change Carmen's power. It
// declares PerObject now: what it gives Carmen depends on Carmen and the
// lord alone, so the Demon grant on the Scout can't change it.

func TestCarmenBesideClavilenoUnderALordAsksOnlyWhereItReadsCarmen(t *testing.T) {
	parallelUnlessRace(t)
	board := func(static string, staticLine string, aims ...string) a10216Board {
		return a10216Board{
			perms: [][3]any{
				{"Carmen, Cruel Skymarcher", "Legendary Creature — Vampire Soldier", 2},
				{"Vampire Scout", "Creature — Vampire Scout", 1},
				{a10216Clavileno, "Legendary Creature — Vampire Cleric", 2},
				{static, staticLine, 2},
			},
			attack: []string{"Carmen, Cruel Skymarcher", "Vampire Scout"},
			aims:   aims,
			grave:  true,
		}
	}
	const sovereign, merfolk = "Merfolk Sovereign", "Creature — Merfolk Noble"
	a10216Check(t, map[string]a10216Board{
		"Clavileño on another Vampire, beside Merfolk Sovereign": board(sovereign, merfolk, "Vampire Scout", "Grave Bear"),
	}, map[string]a10216Board{
		// The type change is on Carmen, whose power sets what she may
		// return.
		"Clavileño on Carmen, beside Merfolk Sovereign": board(sovereign, merfolk, "Carmen, Cruel Skymarcher", "Grave Bear"),
		// Coat of Arms counts the creatures that share a type with each
		// one: a type change on another creature can change it.
		"Clavileño on another Vampire, beside Coat of Arms": board("Coat of Arms", "Artifact", "Vampire Scout", "Grave Bear"),
	})
}
