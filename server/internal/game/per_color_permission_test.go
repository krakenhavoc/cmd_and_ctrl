package game

import (
	"slices"
	"testing"
)

// per_color_permission_test.go — S82 GAP9 seam S9-16 (#6479): a per-type
// budget over the five colours (Neon Graveyard).

func TestPermissionTypeChoicesReadsColours(t *testing.T) {
	p := &CastPermission{Zone: ZoneGraveyard, PerType: ColorPermissionTypes}
	for _, tc := range []struct {
		name string
		card Card
		want []string
	}{
		{"mono red", Card{TypeLine: "Creature — Goblin", ManaCost: "{R}"}, []string{PermissionColorRed}},
		{"white-blue", Card{TypeLine: "Creature — Bird", ManaCost: "{W}{U}"}, []string{PermissionColorWhite, PermissionColorBlue}},
		{"colourless", Card{TypeLine: "Artifact Creature — Golem", ManaCost: "{2}"}, nil},
		{"a land is played, not cast", Card{TypeLine: "Land", Colors: []string{"G"}}, nil},
	} {
		if got := p.PermissionTypeChoices(tc.card); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	p.PerTypeUsed = []string{PermissionColorBlue}
	if got := p.PermissionTypeChoices(Card{TypeLine: "Creature — Bird", ManaCost: "{W}{U}"}); !slices.Equal(got, []string{PermissionColorWhite}) {
		t.Errorf("with blue spent: %v, want white", got)
	}
	if got := p.PermissionTypeChoices(Card{TypeLine: "Creature — Fish", ManaCost: "{U}"}); got != nil {
		t.Errorf("a blue spell with blue spent: %v, want none", got)
	}
}
