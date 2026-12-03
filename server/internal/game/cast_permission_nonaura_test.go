package game

import "testing"

// NonAuraOnly is Mischievous Lookout's "non-Aura" (S82 GAP7 f121): an Aura
// card does not qualify, any other permanent card does, and the zero filter
// still matches everything.
func TestPermissionFilterNonAuraOnly(t *testing.T) {
	aura := Card{Name: "Pacifism", TypeLine: "Enchantment — Aura"}
	enchantment := Card{Name: "Honor", TypeLine: "Enchantment"}
	artifact := Card{Name: "Rock", TypeLine: "Artifact — Equipment"}
	f := PermissionFilter{NonAuraOnly: true}
	if f.Matches(aura) {
		t.Error("an Aura matched the non-Aura filter")
	}
	for _, c := range []Card{enchantment, artifact} {
		if !f.Matches(c) {
			t.Errorf("%s did not match the non-Aura filter", c.Name)
		}
	}
	if !(PermissionFilter{}).Matches(aura) {
		t.Error("the zero filter stopped matching an Aura")
	}
}
