package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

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
