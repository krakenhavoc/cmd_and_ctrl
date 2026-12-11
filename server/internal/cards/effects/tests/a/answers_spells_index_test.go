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

var (
	answersByOracleOnce sync.Once
	answersByOracle     map[string]effects.Spec
)

// declaredAnswersOf returns the Purpose.Answers the catalog spec
// registered under oracleID (a face's "#n" included) declares, failing
// the test when there is none or it has another name.
func declaredAnswersOf(t *testing.T, oracleID, name string) game.Answers {
	t.Helper()
	answersByOracleOnce.Do(func() {
		all := effects.All()
		answersByOracle = make(map[string]effects.Spec, len(all))
		for _, s := range all {
			answersByOracle[s.OracleID] = s
		}
	})
	s, ok := answersByOracle[oracleID]
	if !ok {
		t.Fatalf("no catalog spec registered under %s (%s)", oracleID, name)
	}
	if s.Name != name {
		t.Fatalf("the spec registered under %s is %q, not %q", oracleID, s.Name, name)
	}
	return s.Purpose.Answers
}
