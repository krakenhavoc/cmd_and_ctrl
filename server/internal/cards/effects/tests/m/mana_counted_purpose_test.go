package testsm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestManaCountedDeclarations: a ritual that adds mana for each of
// something says what it counts (#7242), so the bot can tell when it adds
// nothing.
func TestManaCountedDeclarations(t *testing.T) {
	for _, c := range []struct {
		oracle, name string
		want         game.Purpose
	}{
		{"08e90e85-4103-4acb-a8a7-e1329b460aa7", "Brightstone Ritual", game.Purpose{ManaCounted: game.ManaCountCreaturesOfSubtype, ManaCountSubtype: "Goblin"}},
		{"4b977117-741c-4157-8fcf-719e475a8a4c", "Battle Hymn", game.Purpose{ManaCounted: game.ManaCountCreatures}},
		{"39419d29-47e7-4d71-953b-96a2e14ae964", "Songs of the Damned", game.Purpose{ManaCounted: game.ManaCountCreatureCardsInYourGraveyard}},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		c.want.Answers, c.want.ManaOnly = game.AnswerValue, true
		if spec.Purpose != c.want {
			t.Errorf("%s declares %+v, want %+v", c.name, spec.Purpose, c.want)
		}
	}
}
