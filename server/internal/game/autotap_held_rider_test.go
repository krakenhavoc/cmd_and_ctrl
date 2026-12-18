package game

import "testing"

// autotap_held_rider_test.go — #6954 (ADR 0136's amendment of
// 2026-12-18, option (a)). A spend rider that fires on the spell (Path
// of Ancestry's scry) ranked above every held-card consideration, so the
// rider land was tapped even when the colour it would have kept was the
// only way to cast a held card this turn. Now a plan that leaves more
// held cards payable may give up the rider; riders still decide between
// plans that leave the same held cards payable. The file also holds
// #6858's leftovers: a mana creature's case, and a Signet left untapped
// counted as a source for a held card.

// Seed 31400, table 4: Esper Sentinel's {W} with a Plains and Path of
// Ancestry, whose rider fires on a creature spell, beside a held {R}
// card. Tapping Path leaves the Plains, which cannot pay {R}; the
// Plains pays and Path stays untapped for the held card.
func TestAutoTapGivesUpAFiringRiderForAHeldCard(t *testing.T) {
	for _, tc := range []struct {
		name, held string
		wantRider  bool
	}{
		{"a held card only the rider land can pay", "{R}", false},
		{"a held card either land can pay", "{W}", true},
		{"nothing held", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			advanceTo(t, g, StepPrecombatMain)
			p := g.Seats[0]
			path := pushIntrinsicPermanent(g, p, "Rider Land", "Land",
				[]ManaAbilityShape{{TapCost: true, Produced: "{W|R}", SpendRiders: []ManaSpendRider{hasteForCreatures()}}}, nil)
			plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
			if tc.held != "" {
				pushHandSpell(p, "Held Card", "Enchantment", tc.held)
			}
			sentinel := pushHandSpell(p, "Test Sentinel", "Artifact Creature — Golem", "{W}")

			castHeld(t, g, p, sentinel)
			if got := tappedForTest(g, path); got != tc.wantRider {
				t.Errorf("rider land tapped = %v, want %v", got, tc.wantRider)
			}
			if got := tappedForTest(g, plains); got == tc.wantRider {
				t.Errorf("Plains tapped = %v, want %v", got, !tc.wantRider)
			}
		})
	}
}

// #6858's leftovers. Seeds 21417 and 21201: a mana creature tapped where
// lands pay and the held card is still payable without the creature.
// Llanowar Elves, a Forest and a land making {G} or {U} (Command
// Tower's shape) pay a {G} creature beside a held {U} card: the Forest
// pays, so the Elf stays untapped and the Tower keeps the {U}.
func TestAutoTapKeepsAManaCreatureWhenTheLandsCoverTheHeldCard(t *testing.T) {
	withSpareKeepCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	tower := pushIntrinsicPermanent(g, p, "Test Tower", "Land",
		[]ManaAbilityShape{{TapCost: true, Produced: "{G|U}", Label: "Add {G} or {U}"}}, nil)
	pushHandSpell(p, "Held Card", "Enchantment", "{U}")
	spell := pushHandSpell(p, "Test Bear", "Creature — Bear", "{G}")

	castHeld(t, g, p, spell)
	if tappedForTest(g, elf) {
		t.Error("Llanowar Elves was tapped; the Forest pays and the Tower keeps the held card's {U}")
	}
	if tappedForTest(g, tower) {
		t.Error("the Tower was tapped and left the held {U} card unpayable")
	}
	if !tappedForTest(g, forest) {
		t.Error("the Forest stayed untapped")
	}
}

// #6858's other leftover: a Signet left untapped is a source for a held
// card, funded from another source left. Forest, Mountain, Llanowar
// Elves and Boros Signet pay a {1}{G} creature beside a held {R} card.
// Forest and Mountain pay, and the Elf funds the Signet's {R} later; so
// the Elf stays untapped. Counting only the plain sources, the Mountain
// looked like the held card's only {R}, and the Elf paid the {1}.
func TestAutoTapCountsASignetLeftAsASourceForAHeldCard(t *testing.T) {
	withSpareKeepCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	signet := pushBattlefieldForTest(g, p.ID, "Boros Signet", "Artifact", testKeepCostedBoros)
	pushHandSpell(p, "Held Card", "Enchantment", "{R}")
	spell := pushHandSpell(p, "Test Bear", "Creature — Bear", "{1}{G}")

	castHeld(t, g, p, spell)
	if tappedForTest(g, elf) {
		t.Error("Llanowar Elves was tapped; the Elf can fund the Boros Signet's {R} for the held card")
	}
	if tappedForTest(g, signet) {
		t.Error("Boros Signet was tapped")
	}
}
