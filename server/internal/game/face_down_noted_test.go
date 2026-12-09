package game

import "testing"

// face_down_noted_test.go — S82 GAP11 seam S11-10 (#6479): a listed body
// whose text is one granted bundle, and a noted name on the listing (Magar
// of the Magic Strings).

func TestListedGrantTextKeyIsAGrantOnlyComposite(t *testing.T) {
	key := ListedGrantTextKey("some-card/body")
	if key != "|grant:some-card/body" {
		t.Fatalf("key %q, want the grant-only composite", key)
	}
	base, grants := splitCatalogKeyGrants(key)
	if base != "" || len(grants) != 1 || grants[0] != "grant:some-card/body" {
		t.Errorf("split %q %v", base, grants)
	}
	c := Card{FaceDown: true, FaceDownKind: FaceDownTurned, OracleID: "some-instant", TypeLine: "Instant"}
	c.FaceDownListed = &FaceDownListing{Types: []string{"Creature"}, Power: 3, Toughness: 3, TextKey: key, NotedName: "Some Instant"}
	if got := printedTextKeyOf(&c); got != key {
		t.Errorf("text key %q, want the bundle's", got)
	}
	ch := faceDownCharacteristic(c)
	if ch.Power != 3 || ch.Toughness != 3 || len(ch.Types) != 1 || ch.Types[0] != "Creature" || ch.Name != "" {
		t.Errorf("body %+v, want a nameless 3/3 creature", ch)
	}
}

func TestNotedNameRidesTheListing(t *testing.T) {
	c := Card{FaceDown: true, FaceDownKind: FaceDownTurned}
	if NotedNameOf(&c) != "" || NotedNameOf(nil) != "" {
		t.Error("a card with no listing has a noted name")
	}
	c.FaceDownListed = &FaceDownListing{NotedName: "Lightning Bolt"}
	if NotedNameOf(&c) != "Lightning Bolt" {
		t.Errorf("noted name %q", NotedNameOf(&c))
	}
	cp := copyFaceDownListing(c.FaceDownListed)
	if cp.NotedName != "Lightning Bolt" {
		t.Errorf("a copied listing lost its noted name: %+v", cp)
	}
	cloned := cloneCard(c)
	if NotedNameOf(&cloned) != "Lightning Bolt" {
		t.Error("a cloned card lost its noted name")
	}
	c.ClearFaceDown()
	if NotedNameOf(&c) != "" {
		t.Error("turning it face up kept the noted name")
	}
}
