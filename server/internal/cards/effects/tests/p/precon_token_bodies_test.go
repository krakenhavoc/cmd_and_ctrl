package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// precon_token_bodies_test.go — the precons5 sweep (#3615): cards in the
// arena's deck lists that declared how many tokens they make but not what
// the tokens are, so #7011's token body was not read and each creature
// token was priced at the flat TokenWeight. Elemental Eruption's 4/4 flier
// was priced 0.10 and never cast on otc-desert-bloom (0 of 34 windows, 6
// seat-games). Each row now declares its creature tokens' body, as
// Migratory Route and Chitterspitter do.

func TestArenaTokenMakersDeclareTheirBodies(t *testing.T) {
	for _, tc := range []struct {
		name, oracleID string
		// row is the activated row's index, or -1 for the card's own purpose.
		row                  int
		tokens, power, tough int
		keywords             string
	}{
		{"Blade Splicer", "194166ad-0179-42a3-86b9-ba7f322ec576", -1, 1, 3, 3, ""},
		{"Elemental Eruption", "8629fdef-dbbe-4a97-a7e1-6b1646f4ca0b", -1, 1, 4, 4, "flying,prowess"},
		{"Grist, the Hunger Tide", "0efb0d7e-dea0-4817-a243-15066e9ef333", 0, 1, 1, 1, ""},
		{"Stone Idol Generator", "411c3636-a5b3-42fa-8020-ceacf581a4f3", 0, 1, 6, 12, "trample"},
		{"Thopter Engineer", "4ac53b34-20d2-4a53-bade-4f998fb6ae67", -1, 1, 1, 1, "flying"},
		{"Woe Strider", "3adbd963-e85d-4569-963a-4472594f06f9", -1, 1, 0, 1, ""},
		{"Garruk, Cursed Huntsman", "e0cef79c-ad47-4cbc-9d73-a913e487ccb7", 0, 2, 2, 2, ""},
		{"Void Attendant", "34f3ec68-871f-4b94-b497-04f71aea88c9", 0, 1, 1, 1, ""},
		{"Bastion of Remembrance", "c7f33cea-2ec8-4081-9208-a5b1d86721b3", -1, 1, 1, 1, ""},
		{"Increasing Devotion", "7a5ff4d4-27b7-47d4-ba88-970c63c4e3fb", -1, 5, 1, 1, ""},
		{"Liliana, Death's Majesty", "7fca595e-1902-40fd-a359-622caa612b6a", 0, 1, 2, 2, ""},
		{"Lingering Souls", "0b8c3337-04dd-4798-8203-6d8b8cfb936b", -1, 2, 1, 1, "flying"},
		{"Raise the Alarm", "5b2364d7-a811-4595-a1b4-224c70555ffa", -1, 2, 1, 1, ""},
		// data82 (#8075): Ulamog's Dreadsire's 10/10 was +0.20 and never
		// made in 39 offers.
		{"Ulamog's Dreadsire", "2afefaab-c614-4fca-afba-d8d206d9a8b9", 0, 1, 10, 10, ""},
		{"Skycat Sovereign", "84adce5c-39c7-425e-b163-4a1a3977364b", 0, 1, 1, 1, "flying"},
		{"Ugin, the Ineffable", "18bdc181-9592-4147-81fb-7f83ce137f70", 0, 1, 2, 2, ""},
		{"Broodmate Tyrant", "9b984236-39cf-4552-827b-e81c26cfb388", -1, 1, 5, 5, "flying"},
		{"Deep Forest Hermit", "80e9a42e-f4f4-4bfc-91a2-ad124737dca2", -1, 4, 1, 1, ""},
		// data171 (#10177): Cemetery Reaper's Zombie was +0.60 and never
		// made in 66 offers; Trading Post's Goat had the same gap.
		{"Cemetery Reaper", "70fa209f-5e79-44de-81ce-1d8d0d8c1006", 0, 1, 2, 2, ""},
		{"Trading Post", "63788566-e25a-44bb-bb55-197e1b93b3e8", 1, 1, 0, 1, ""},
	} {
		spec, ok := effects.Lookup(tc.oracleID)
		if !ok {
			t.Errorf("%s is not registered", tc.name)
			continue
		}
		p := spec.Purpose
		if tc.row >= 0 {
			if tc.row >= len(spec.Activated) {
				t.Errorf("%s has no activated row %d", tc.name, tc.row)
				continue
			}
			p = spec.Activated[tc.row].Purpose
		}
		if p.Tokens != tc.tokens || p.CreatureTokens != tc.tokens || p.CreatureTokenPower != tc.power ||
			p.CreatureTokenToughness != tc.tough || p.CreatureTokenKeywords != tc.keywords {
			t.Errorf("%s declares tokens %d, creature tokens %d, body %d/%d %q; want %d %d/%d %q",
				tc.name, p.Tokens, p.CreatureTokens, p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords,
				tc.tokens, tc.power, tc.tough, tc.keywords)
		}
	}
}

// Lord Windgrace's −11 is its third row; checked on its own because the
// row index is the only thing that differs.
func TestLordWindgraceUltimateDeclaresItsCats(t *testing.T) {
	spec, ok := effects.Lookup("38a55562-1e2d-4240-9454-219a4a25d38d")
	if !ok {
		t.Fatal("Lord Windgrace is not registered")
	}
	var found bool
	for _, row := range spec.Activated {
		p := row.Purpose
		if p.Tokens == 6 {
			found = true
			if p.CreatureTokens != 6 || p.CreatureTokenPower != 2 || p.CreatureTokenToughness != 2 || p.CreatureTokenKeywords != "forestwalk" {
				t.Errorf("Lord Windgrace's −11 declares %+v, want six 2/2 forestwalk creature tokens", p)
			}
		}
	}
	if !found {
		t.Error("Lord Windgrace has no row declaring six tokens")
	}
}
