package game

import "testing"

// #8393: the summary of a top-of-library permission's filter, and the
// clauses it cannot say set Narrow.
func TestTopOfLibraryPlayOfFilter(t *testing.T) {
	cases := []struct {
		name     string
		f        PermissionFilter
		castOnly bool
		want     TopOfLibraryPlay
	}{
		{"Future Sight", PermissionFilter{}, false, TopOfLibraryPlay{Lands: true, Spells: true}},
		{"Bolas's Citadel cast only", PermissionFilter{}, true, TopOfLibraryPlay{Spells: true}},
		{"Courser", PermissionFilter{LandsOnly: true}, false, TopOfLibraryPlay{Lands: true}},
		{"Mystic Forge", PermissionFilter{NonLandOnly: true, ArtifactOrColorlessOnly: true}, false, TopOfLibraryPlay{Spells: true, Types: "artifact colorless"}},
		{"Precognition Field", PermissionFilter{InstantOrSorceryOnly: true}, false, TopOfLibraryPlay{Spells: true, Types: "instant sorcery"}},
		{"Bird spells", PermissionFilter{CreatureOnly: true, CreatureType: "Bird"}, false, TopOfLibraryPlay{Spells: true, Types: "creature", CreatureTypes: "Bird"}},
		{"two creature types", PermissionFilter{NonLandOnly: true, CreatureTypesAny: [2]string{"Angel", "Human"}}, false, TopOfLibraryPlay{Spells: true, CreatureTypes: "Angel Human"}},
		{"a land card type", PermissionFilter{CardType: "Land"}, false, TopOfLibraryPlay{Lands: true}},
		{"snow", PermissionFilter{SnowOnly: true}, false, TopOfLibraryPlay{Lands: true, Spells: true, Narrow: true}},
		{"noncreature or a Spider", PermissionFilter{NonLandOnly: true, NoncreatureOrCreatureType: "Spider"}, false, TopOfLibraryPlay{Spells: true, Narrow: true}},
	}
	for _, c := range cases {
		if got := topOfLibraryPlayOfFilter(c.f, c.castOnly); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// A card with no library permission, or one over another zone, has no
// summary; two permissions on one card open what either does.
func TestTopOfLibraryPlayOfDef(t *testing.T) {
	if got := topOfLibraryPlayOf(&CardDef{}); got != nil {
		t.Errorf("no permission: %+v", got)
	}
	graveyard := &CardDef{CastPermissions: []CastPermission{{Zone: ZoneGraveyard}}}
	if got := topOfLibraryPlayOf(graveyard); got != nil {
		t.Errorf("a graveyard permission: %+v", got)
	}
	two := &CardDef{CastPermissions: []CastPermission{
		{Zone: ZoneLibrary, TopOfLibraryOnly: true, Filter: PermissionFilter{LandsOnly: true}},
		{Zone: ZoneLibrary, TopOfLibraryOnly: true, Filter: PermissionFilter{CreatureOnly: true}},
	}}
	want := TopOfLibraryPlay{Lands: true, Spells: true, Types: "creature"}
	if got := topOfLibraryPlayOf(two); got == nil || *got != want {
		t.Errorf("lands and creatures: %+v, want %+v", got, want)
	}
}
