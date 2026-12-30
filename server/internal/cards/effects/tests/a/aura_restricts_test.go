package testsa

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9336: a harm Aura whose statics only restrict its host says what they
// stop (Purpose.AuraRestricts, derived from StaticAbility.AttachedRestricts),
// and one that does more says nothing.
func TestRestrictionAurasSayWhatTheyStop(t *testing.T) {
	cases := []struct {
		name, oracle string
		want         []string
	}{
		{"Pacifism", "5f5e0b10-c8cf-450c-bfd3-bcb0528ec330", []string{"cant_attack", "cant_block"}},
		{"Bound in Silence", "b8cee34a-710d-4c09-b475-0e4754eccd66", []string{"cant_attack", "cant_block"}},
		{"Arrest", "81728b98-8cf9-4734-a318-69184bb4d15c", []string{"cant_attack", "cant_block", "cant_activate", "cant_activate_mana"}},
		{"Faith's Fetters", "2b2d76f5-4c9b-49dc-b202-68095e2d9b29", []string{"cant_attack", "cant_block", "cant_activate"}},
		{"Bitter Chill", "be0dcad2-8e84-4e9f-b69c-837b40b8fb83", nil},
	}
	for _, c := range cases {
		p := game.CardPurposeOf(game.Card{OracleID: c.oracle})
		if p.Aura != game.AuraHarm {
			t.Errorf("%s: aura = %q, want harm", c.name, p.Aura)
		}
		if got := p.AuraRestricts.Names(); !slices.Equal(got, c.want) {
			t.Errorf("%s: aura_restricts = %v, want %v", c.name, got, c.want)
		}
	}
}
