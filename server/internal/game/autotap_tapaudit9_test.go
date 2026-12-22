package game

import "testing"

// autotap_tapaudit9_test.go — tapaudit9, #7160. #7030's retry (lessDearCostedLocked)
// leaves out one dear permanent at a time, so a plan that needs two of the
// first plan's dear sources left out to reach its Signets was never found:
// Utter End {2}{W}{B} paid Hallowed Fountain into Orzhov Signet, Mana
// Confluence and a Treasure, where the Treasure funding Dimir Signet pays
// the same and Mana Confluence's life is kept (seed 39108 r11).

// A Plains, an Orzhov Signet, an Izzet Signet, Mana Confluence and two
// Treasures pay {2}{W}{B}. The plain plan spends three dear sources; one is
// unavoidable. The Plains funds the Orzhov Signet ({W}{B}) and one dear
// source the Izzet Signet ({U}{R}). That is Mana Confluence, not a
// Treasure: a point of life is reached for before a sacrifice, the
// planner's tier order (tapSource.lastResort), so both Treasures stay.
func TestAutoTapSparesTwoDearSourcesWithTwoSignets(t *testing.T) {
	g, p, ids := partialTable(t, "zz-plains", "zz-orzhov", "zz-izzet")
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPartialConfluence)
	treasures := pushTreasures(g, p, 2)

	if err := castAutoTapped(g, p, "{2}{W}{B}"); err != nil {
		t.Fatalf("auto-tapped {2}{W}{B}: %v", err)
	}
	left := 0
	for _, id := range treasures {
		if g.Battlefield.Contains(id) {
			left++
		}
	}
	if spent := 2 - left + confluencesTapped(g, p); spent != 1 {
		t.Errorf("%d dear sources spent, want 1: the Izzet Signet spares the second", spent)
	}
	if left != 2 {
		t.Errorf("%d Treasures left, want 2: Mana Confluence funds the Izzet Signet first", left)
	}
	for _, s := range []string{"zz-orzhov", "zz-izzet"} {
		if !tappedForDearTest(g, ids[s][0]) {
			t.Errorf("%s was not tapped", s)
		}
	}
}

// The guard: with no second Signet, one Treasure and Mana Confluence both
// pay (Plains into Orzhov Signet makes two of the four), as before.
func TestAutoTapStillSpendsTwoDearSourcesWithOneSignet(t *testing.T) {
	g, p, ids := partialTable(t, "zz-plains", "zz-orzhov")
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPartialConfluence)
	treasures := pushTreasures(g, p, 2)

	if err := castAutoTapped(g, p, "{2}{W}{B}"); err != nil {
		t.Fatalf("auto-tapped {2}{W}{B}: %v", err)
	}
	left := 0
	for _, id := range treasures {
		if g.Battlefield.Contains(id) {
			left++
		}
	}
	if !tappedForDearTest(g, ids["zz-orzhov"][0]) {
		t.Error("the Orzhov Signet was not tapped")
	}
	if spent := 2 - left + confluencesTapped(g, p); spent != 2 {
		t.Errorf("%d dear sources spent, want 2", spent)
	}
}
