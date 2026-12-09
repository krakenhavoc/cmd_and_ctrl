package game

import "testing"

// TestTextBoxPartKeyRoundTrips: the part names the card's base key, a
// grant riding on that key is dropped, and only a text-box part parses.
func TestTextBoxPartKeyRoundTrips(t *testing.T) {
	if got := TextBoxPartKey(""); got != "" {
		t.Errorf("empty key gave %q", got)
	}
	part := TextBoxPartKey("abc" + grantKeySeparator + GrantKey("x"))
	if part != TextBoxPartPrefix+"abc" {
		t.Fatalf("part %q, want the base key only", part)
	}
	if lender, ok := TextBoxPartLender(part); !ok || lender != "abc" {
		t.Errorf("lender %q %v, want abc", lender, ok)
	}
	if _, ok := TextBoxPartLender(MergedPartKey("abc")); ok {
		t.Error("a merged part parsed as a text-box part")
	}
}

// TestGiveTextBoxOfGivesNothingFromAFaceDownLender: CR 708.2a.
func TestGiveTextBoxOfGivesNothingFromAFaceDownLender(t *testing.T) {
	var c Characteristic
	lender := &Card{FaceDown: true, Keywords: []string{"flying"}}
	GiveTextBoxOf(&c, lender, &Card{})
	if len(c.Abilities) != 0 || len(c.GrantedAbilities) != 0 {
		t.Errorf("a face-down lender gave %v %v", c.Abilities, c.GrantedAbilities)
	}
	GiveTextBoxOf(&c, &Card{Keywords: []string{"flying"}}, &Card{})
	if len(c.Abilities) != 1 || c.Abilities[0] != "flying" {
		t.Errorf("a face-up lender's keyword: %v", c.Abilities)
	}
}

// TestBackupSharesOfIgnoresAMissingRef: no ref, no share.
func TestBackupSharesOfIgnoresAMissingRef(t *testing.T) {
	if _, ok := BackupSharesOf(nil); ok {
		t.Error("a nil ref shared something")
	}
	if !(BackupShare{}).Empty() || (BackupShare{Keywords: []string{"flying"}}).Empty() {
		t.Error("Empty is wrong")
	}
}
