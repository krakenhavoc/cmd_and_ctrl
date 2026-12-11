package game

import (
	"testing"

	"github.com/google/uuid"
)

// A retarget moves each keyword ability with its target's slot, as it moves
// a divided amount (CR 115.7c); a slot that did not change keeps its share.
func TestKeywordDivisionFollowsARetarget(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	div := []DividedKeyword{
		{KeywordAbility: KeywordAbility{ID: "flying", Name: "flying", Token: "flying"}, Target: a},
		{KeywordAbility: KeywordAbility{ID: "ward", Name: "ward", Part: KeywordPartKey("ward", "x")}, Target: b},
	}
	old := []TargetRef{{Kind: TargetCard, ID: a}, {Kind: TargetCard, ID: b}}
	next := []TargetRef{{Kind: TargetCard, ID: a}, {Kind: TargetCard, ID: c}}
	got := remapKeywordDivisionLocked(div, old, next)
	if got[0].Target != a || got[1].Target != c {
		t.Fatalf("remapped to %v, %v; want flying on a, ward on c", got[0].Target, got[1].Target)
	}
	if div[1].Target != b {
		t.Error("the remap wrote through to the item's old division")
	}
	if out := remapKeywordDivisionLocked(div, old, next[:1]); out[1].Target != b {
		t.Error("a retarget whose slots do not pair must leave the division as it was")
	}
}

// The division is announced only from exactly one sacrificed creature, and
// never names it as a target (Some Disassembly Required's "other").
func TestKeywordDivisionRefusesTheSacrificedCreatureAndTwoSacrifices(t *testing.T) {
	g := &Game{}
	s1, s2 := uuid.New(), uuid.New()
	if _, err := g.settleKeywordDivisionLocked([]uuid.UUID{s1, s2}, nil, nil); err == nil {
		t.Error("two sacrifices accepted")
	}
	if _, err := g.settleKeywordDivisionLocked([]uuid.UUID{s1}, []TargetRef{{Kind: TargetCard, ID: s1}}, nil); err == nil {
		t.Error("the sacrificed creature accepted as a target")
	}
	if div, err := g.settleKeywordDivisionLocked([]uuid.UUID{s1}, nil, nil); err != nil || div != nil {
		t.Errorf("no target: %v %v, want an empty division", div, err)
	}
	if _, err := g.settleKeywordDivisionLocked([]uuid.UUID{s1}, nil, map[string]uuid.UUID{"flying": s2}); err == nil {
		t.Error("a division with no target accepted")
	}
}
