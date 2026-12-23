package testsms

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// needs_land_types_test.go — #7442: a spell that does nothing without a
// land of some type declares the types (Purpose.NeedsLandTypes).

func TestNeedsLandTypesGuard(t *testing.T) {
	refusal := func(spec effects.Spec) (msg string) {
		defer func() {
			if r := recover(); r != nil {
				msg, _ = r.(string)
			}
		}()
		spec.Name = "Test Card"
		effects.CheckSpecPurposes(spec)
		return ""
	}
	needs := func(types string) game.Purpose { return game.Purpose{NeedsLandTypes: types} }
	for _, c := range []struct {
		name string
		spec effects.Spec
		want string // "" = accepted
	}{
		{"one type", effects.Spec{Purpose: needs("Swamp")}, ""},
		{"several types", effects.Spec{Purpose: needs("Gate Power-Plant Urza's")}, ""},
		{"a creature type", effects.Spec{Purpose: needs("Goblin")}, "no land type"},
		{"a plural", effects.Spec{Purpose: needs("Swamps")}, "no land type"},
		{"on an activated row", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Purpose: needs("Gate")}}}, "off the card"},
	} {
		if got := refusal(c.spec); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want a refusal containing %q", c.name, got, c.want)
		}
	}
}

// The catalog's declarations: each of these spells is a count of its
// caster's lands of one type, and nothing else.
func TestSpellsThatOnlyCountALandTypeDeclareIt(t *testing.T) {
	for oracle, want := range map[string]string{
		"dd397a32-06b0-4530-b075-412e2881aa53": "Island",   // Flow of Ideas
		"63500b81-8fac-4208-91d3-0fe642899d87": "Plains",   // Landbind Ritual
		"3bc0bd36-70be-4180-9fb3-b10ce054107b": "Swamp",    // Consuming Corruption
		"a88a1c53-7de3-423a-a95a-24ed5666ab96": "Swamp",    // Corrupt
		"49dddec0-d958-4810-8c6e-225fc8118c8f": "Swamp",    // Defile
		"86e64a29-6ed1-451b-a114-f74341322eeb": "Swamp",    // Mind Sludge
		"3e0756d8-c2bd-40f1-a281-0828c5a2da03": "Swamp",    // Mire's Toll
		"84ee0da2-d886-4603-9aaa-bc5326a424d7": "Swamp",    // Tendrils of Corruption
		"8018419c-ea19-499b-a33a-7c20b35bce7b": "Mountain", // Downhill Charge
		"b3119f27-45fd-4411-8a09-5f8d3cd8d927": "Mountain", // Eternal Flame
		"af6a8149-a849-4e6a-bf9d-e6b4bb9b1a04": "Mountain", // Jaws of Stone
		"13958d6f-25f9-4a6c-a16c-e7a20e1b9117": "Mountain", // Rockslide Ambush
		"3513d862-ef0d-4949-b33a-3fa9437cc444": "Mountain", // Seismic Strike
		"ef84d5e2-5db7-40e7-af49-a2f6f494a8a4": "Mountain", // Spire Barrage
		"0c3bf4e1-d91e-4dd3-a800-e40971222c71": "Mountain", // Spitting Earth
		"868b758c-e21c-4079-a1fc-4c89af106f4b": "Forest",   // Howl of the Night Pack
		"5cd064b9-1277-4edc-bf2c-82eb5e62f9d7": "Forest",   // Primal Bellow
		"3b97bf8e-d5c4-4eae-a453-73456e0461a1": "Gate",     // Gates Ablaze
	} {
		p := game.CardPurposeOf(game.Card{OracleID: oracle})
		if p.NeedsLandTypes != want {
			t.Errorf("%s declares NeedsLandTypes %q, want %q", oracle, p.NeedsLandTypes, want)
		}
	}
}
