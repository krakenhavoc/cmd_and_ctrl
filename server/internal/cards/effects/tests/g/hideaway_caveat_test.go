package testsg

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Printed, a hidden spell is cast while the ability resolves or not at all.
// These cards let it wait until later in the turn, so none may say it is
// complete (#9066). Smuggler's Buggy asks during the resolution and does.
func TestCardsWhoseHiddenSpellMayWaitSaySo(t *testing.T) {
	for oracle, name := range map[string]string{
		"2e420001-2b3d-4eb7-b01c-3a49d5e241c2": "Rabble Rousing",
		"7cb9e29f-835f-4155-a2a5-4b778866c773": "Mosswort Bridge",
		"3589bcfc-42b0-414a-adce-bc690dc631c8": "Windbrisk Heights",
		"690c7f8e-fea2-4920-afa7-02ff120701a1": "Spinerock Knoll",
		"463fc699-f4fc-4112-a6b3-6dcb642203e6": "Howltooth Hollow",
		"f748b2fb-6c2a-400a-8e96-fa4e4a1dfe80": "Shelldock Isle",
		"283f743f-6e79-49de-b7ed-08e6ffb64cc6": "Clive's Hideaway",
		"65c32889-3d70-449f-af76-05385c78c5a9": "Evercoat Ursine",
		"117d89b2-b4c0-4421-a631-37810c0e0969": "Fight Rigging",
		"8f5b71fd-469f-4370-a806-9bfefbae03a2": "Collector's Cage",
		"9babcd0a-531f-417d-905e-b916a87112bb": "Cemetery Tampering",
		"befc5986-f06c-40a4-98ee-ffcace4ceaa8": "Wiretapping",
		"2c2e4b19-ac88-426a-9f1b-ac305cd512e8": "Widespread Thieving",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessCaveats || !slices.Equal(spec.Caveats, []string{effects.HiddenPlayCaveat}) {
			t.Errorf("%s: name %q, completeness %s, caveats %q", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	if spec, ok := effects.Lookup("e19e1e83-75e5-4cfa-8d50-8ed0b027a202"); !ok || spec.Completeness != effects.CompletenessFull {
		t.Errorf("Smuggler's Buggy: %s", spec.Completeness)
	}
}

// Cards exiled "until" something are exiled one at a time, one trigger each
// (Laelia's ruling); the engine moves them together. These cards count one, so
// each says so (#9066).
func TestCardsThatCountOneExileForACascadeSaySo(t *testing.T) {
	for oracle, name := range map[string]string{
		"a0be9bb2-3234-4c6c-b8ce-0879b1f43003": "Laelia, the Blade Reforged",
		"d97553bf-6763-4a7b-8d82-1b438a22aa62": "The War Doctor",
		"4e7d4fdb-ff80-4192-a78c-78c8bce8c955": "The Heron Moon",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessCaveats || len(spec.Caveats) != 1 {
			t.Errorf("%s: name %q, completeness %s, caveats %q", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}
