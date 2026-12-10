package testsa

import (
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_index_test.go — the declared-answers batch tests
// (#4734 slice 6) pin about 2,400 cards between them. Looking each one
// up with effectstest.SpecNamed walks the whole catalog per row, which
// under -race pushed this package past CI's 30-minute timeout, so the
// batches read one name index built once per test binary instead.

var (
	answersIndexOnce sync.Once
	answersIndex     map[string]game.Answers
)

// declaredAnswers returns the Purpose.Answers the catalog card named
// name declares, failing the test when no card has that name.
func declaredAnswers(t *testing.T, name string) game.Answers {
	t.Helper()
	answersIndexOnce.Do(func() {
		all := effects.All()
		answersIndex = make(map[string]game.Answers, len(all))
		for _, s := range all {
			if _, seen := answersIndex[s.Name]; !seen {
				answersIndex[s.Name] = s.Purpose.Answers
			}
		}
	})
	a, ok := answersIndex[name]
	if !ok {
		t.Fatalf("no catalog card named %q", name)
	}
	return a
}
