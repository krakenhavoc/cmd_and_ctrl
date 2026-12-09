package game

import (
	"slices"
	"testing"
)

// reminder_text_abilities_test.go — S82 seam S11-08: which printed
// activated abilities have reminder text, and the spend tag that reads it.

func TestActivatedReminderLines(t *testing.T) {
	for _, tc := range []struct {
		text           string
		activated, man []bool
	}{
		{"Flying\n{2}, {T}: Draw a card.", []bool{false}, nil},
		{"Cycling {2} ({2}, Discard this card: Draw a card.)", []bool{true}, nil},
		{"Equipped creature gets +2/+0.\nEquip {1} ({1}: Attach to target creature you control.)", []bool{true}, nil},
		{"Equipped creature has \"{T}: Draw a card.\"\nEquip {2}", []bool{false}, nil},
		{"When this enters, draw a card. (Reminder.)\n{T}: Add {G}.", nil, []bool{false}},
		{"{T}: Add {C}. ({C} represents colorless mana.)\n{1}, {T}: Scry 1. (Look at the top card.)\n{2}: Draw a card.", []bool{true, false}, []bool{true}},
		{"+1: Draw a card. (This is reminder text.)\n-3: Return it.", []bool{true, false}, nil},
		{"Swampcycling {2} ({2}, Discard this card: Search.)", []bool{true}, nil},
	} {
		a, m := activatedReminderLines(tc.text)
		if !slices.Equal(a, tc.activated) || !slices.Equal(m, tc.man) {
			t.Errorf("%q: activated %v mana %v, want %v %v", tc.text, a, m, tc.activated, tc.man)
		}
	}
}

func TestManaRestrictReminderText(t *testing.T) {
	tag := []string{ManaRestrictReminderText}
	for _, tc := range []struct {
		name string
		ctx  ManaSpendContext
		want bool
	}{
		{"spell with reminder text", ManaSpendContext{Purpose: SpendPurposeCast, ReminderTextSpell: true}, true},
		{"spell without", ManaSpendContext{Purpose: SpendPurposeCast}, false},
		{"ability with reminder text", ManaSpendContext{Purpose: SpendPurposeActivate, ReminderTextAbility: true}, true},
		{"ability without", ManaSpendContext{Purpose: SpendPurposeActivate}, false},
		{"an ability's flag does not make a spell", ManaSpendContext{Purpose: SpendPurposeCast, ReminderTextAbility: true}, false},
	} {
		if got := tc.ctx.allows(tag); got != tc.want {
			t.Errorf("%s: allows = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// With no card database nothing is known, and a granted row is never the
// object's own text.
func TestAbilityRowHasReminderTextUnknown(t *testing.T) {
	prev := OracleTextFacts
	OracleTextFacts = nil
	t.Cleanup(func() { OracleTextFacts = prev })
	c := Card{OracleID: "x", Name: "X"}
	if AbilityRowHasReminderText(c, AbilityOrigin{Ref: OwnAbilityRef(0)}, false) {
		t.Error("no database: nothing has reminder text")
	}
	if AbilityRowHasReminderText(c, AbilityOrigin{Ref: GrantedAbilityRef("k", 0, 0), Grant: "k"}, false) {
		t.Error("a granted row is not read")
	}
}
