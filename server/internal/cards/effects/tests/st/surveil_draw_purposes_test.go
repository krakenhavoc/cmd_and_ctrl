package testsst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// surveil_draw_purposes_test.go — #7971: six spells that surveil or scry
// and then draw carried the draw on surveil's tail and declared none of
// it, so the heuristic priced them flat. Curate was +0.10 in 149 of 149
// offers and never cast in judged64's 24 precon games. Preordain, which
// declares `Draws: 1, Scry: 2`, is the sibling.
func TestSurveilThenDrawSpellsDeclareTheirDraws(t *testing.T) {
	for _, c := range []struct {
		name, oracleID string
		draws          int
	}{
		{"Opt", "713332c1-5bd8-400f-bfff-c1ca0697a043", 1},
		{"Consider", "4c9bcba6-87b5-4fb3-97ee-6fe5b739337d", 1},
		{"Curate", "75e8907d-f726-4a63-ba8b-c0fd4936734e", 1},
		{"Notion Rain", "f93dbe17-71d1-4542-96ff-81ac6da9513f", 2},
		{"Plan the Heist", "a9471b33-b5b0-408a-9900-6964e5fe42da", 3},
		{"Hymn of the Faller", "ab1379b7-0016-4d2a-a83b-952666e43b89", 1},
	} {
		spec, ok := effects.Lookup(c.oracleID)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		if spec.Purpose.Draws != c.draws || !spec.Purpose.Answers.Has(game.AnswerValue) {
			t.Errorf("%s declares %+v, want %d draw(s) and `value`", c.name, spec.Purpose, c.draws)
		}
	}
}
