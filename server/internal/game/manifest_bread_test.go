package game

import "testing"

// manifest_bread_test.go — S10-21: a listed face-down body with text and a
// "can't be turned face up" rider.

func TestBreadListingHasTheFoodTextAndCantTurnUp(t *testing.T) {
	c := Card{FaceDown: true, FaceDownKind: FaceDownManifested, OracleID: "some-creature", TypeLine: "Creature — Bear"}
	c.FaceDownListed = BreadFaceDownListing()
	if got := printedTextKeyOf(&c); got != TokenKey("food") {
		t.Errorf("text key %q, want the Food token's", got)
	}
	if CanTurnFaceUpForEffect(c) || len(TurnFaceUpOffers(c)) != 0 {
		t.Error("bread can be turned face up")
	}
	plain := Card{FaceDown: true, FaceDownKind: FaceDownManifested, OracleID: "some-creature", TypeLine: "Creature — Bear"}
	if printedTextKeyOf(&plain) != "" || !CanTurnFaceUpForEffect(plain) {
		t.Error("an ordinary manifested creature card changed")
	}
	cp := copyFaceDownListing(c.FaceDownListed)
	if cp.TextKey != c.FaceDownListed.TextKey || !cp.CantTurnFaceUp {
		t.Errorf("a copied listing lost its text or rider: %+v", cp)
	}
}
