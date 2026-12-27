package game

import "testing"

// team_untap_type_choice_test.go: Storage Matrix ("each player chooses
// artifact, creature, or land during their untap step. That player can
// untap only permanents of the chosen type this step") under shared team
// turns (ADR 0248 §7). The team's untap step is each active player's
// (CR 805.4, checked against the pinned CR, 2026-09-25), so each of them
// chooses, the active seat first, and each pick narrows the permanents
// that player controls. Before, the active seat chose once for the whole
// team. Seats 0 and 1 are team 1.
func TestStorageMatrixAsksEachActivePlayerForTheirOwnPermanents(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	active, mate := g.Seats[0].ID, g.Seats[1].ID
	const matrix = "storage-matrix"
	myLand := pushTappedPermanent(g, active, "Forest", "", "Land", true)
	myBear := pushTappedPermanent(g, active, "Bear", "", "Creature", true)
	mateLand := pushTappedPermanent(g, mate, "Island", "", "Land", true)
	mateBear := pushTappedPermanent(g, mate, "Wolf", "", "Creature", true)
	pushTappedPermanent(g, g.Seats[2].ID, "Storage Matrix", matrix, "Artifact", false)
	withCatalogUntapTypeChoices(t, matrix)

	var paused bool
	g.WithWriteLock(func() { paused = g.performUntapStepLocked(0) })
	if !paused {
		t.Fatal("the step did not pause for the type pick")
	}
	first := openUntapTypePick(t, g)
	if first.Chooser != active {
		t.Fatalf("first pick asked of %v, want the active seat", first.Chooser)
	}
	if err := g.ResolveOptionPick(first.ID, active, untapTypeIndex(t, first, "Land")); err != nil {
		t.Fatalf("ResolveOptionPick (active seat): %v", err)
	}
	if !cardByIDForUntapTest(g, myLand).Tapped {
		t.Fatal("a permanent untapped before the whole team had chosen")
	}
	second := openUntapTypePick(t, g)
	if second.Chooser != mate {
		t.Fatalf("second pick asked of %v, want the teammate", second.Chooser)
	}
	if err := g.ResolveOptionPick(second.ID, mate, untapTypeIndex(t, second, "Creature")); err != nil {
		t.Fatalf("ResolveOptionPick (teammate): %v", err)
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceOptionPick && c.PickThen == untapTypeChoiceThen.Key() {
			t.Fatal("a third type pick was asked")
		}
	}
	want := map[string]bool{"active seat's land": false, "active seat's creature": true, "teammate's land": true, "teammate's creature": false}
	got := map[string]bool{
		"active seat's land":     cardByIDForUntapTest(g, myLand).Tapped,
		"active seat's creature": cardByIDForUntapTest(g, myBear).Tapped,
		"teammate's land":        cardByIDForUntapTest(g, mateLand).Tapped,
		"teammate's creature":    cardByIDForUntapTest(g, mateBear).Tapped,
	}
	for name, tapped := range want {
		if got[name] != tapped {
			t.Errorf("%s: tapped %v, want %v", name, got[name], tapped)
		}
	}
}
