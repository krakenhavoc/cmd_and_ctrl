package game

import "testing"

// graveyard_functioning_def_10063_test.go — #10063: a card in a graveyard
// keeps only the abilities that function there (CR 113.6), so moving Eye of
// Nidhogg from a graveyard to a hand changes no rule the other items of its
// batch resolve under.
func TestGraveyardFunctioningDefKeepsOnlyGraveyardAbilities(t *testing.T) {
	d := &CardDef{
		Static: []StaticAbility{
			{Label: "battlefield"},
			{Label: "graveyard", Zones: []ZoneKind{ZoneGraveyard}},
		},
		Triggered: []TriggeredAbility{
			{Key: "battlefield"},
			{Key: "graveyard", Zones: []ZoneKind{ZoneGraveyard}},
		},
		Replacements: []ReplacementEffect{{}, {FromGraveyard: true}},
	}
	got := graveyardFunctioningDef(d)
	if len(got.Static) != 1 || got.Static[0].Label != "graveyard" {
		t.Errorf("statics %+v, want only the graveyard one", got.Static)
	}
	if len(got.Triggered) != 1 || got.Triggered[0].Key != "graveyard" {
		t.Errorf("triggers %+v, want only the graveyard one", got.Triggered)
	}
	if len(got.Replacements) != 1 || !got.Replacements[0].FromGraveyard {
		t.Errorf("replacements %+v, want only the graveyard one", got.Replacements)
	}
	if len(d.Static) != 2 || len(d.Triggered) != 2 || len(d.Replacements) != 2 {
		t.Error("the catalog def was changed")
	}
	// A card whose abilities all work from the battlefield bears no rules there.
	if global, own := defBearsRules(graveyardFunctioningDef(&CardDef{Static: d.Static[:1], Triggered: d.Triggered[:1]})); global || own {
		t.Errorf("a battlefield-only card in a graveyard bears rules (global %v, own %v)", global, own)
	}
	// One with a graveyard static still does (Anger).
	if global, own := defBearsRules(graveyardFunctioningDef(d)); !global && !own {
		t.Error("a card with a graveyard static bears no rules in a graveyard")
	}
}
