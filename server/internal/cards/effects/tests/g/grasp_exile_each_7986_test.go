package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// grasp_exile_each_7986_test.go — #7986 (judged65): Grasp of Fate and
// Bronzebeak Foragers print "When this enters, for each opponent, exile up
// to one target nonland permanent that player controls until this leaves",
// and declare it so the bot prices the cast by those picks.
func TestPerOpponentEnterExilesDeclareIt7986(t *testing.T) {
	for name, id := range map[string]string{
		"Grasp of Fate":       "1b26a54f-6c27-4940-b77e-2a66175c5eff",
		"Bronzebeak Foragers": "0f5f6f3e-1b3c-43e2-b11d-bd454366845c",
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		if !spec.Purpose.EntersExilesEachOpponent {
			t.Errorf("%s declares %+v, want EntersExilesEachOpponent", name, spec.Purpose)
		}
	}
}
