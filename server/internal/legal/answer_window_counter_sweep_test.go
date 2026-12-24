package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_counter_sweep_test.go — #7806. The catalog's plain
// counterspells declare TargetPurpose.Counters, so #7787 reaches them: Mana
// Leak at an opponent's Supreme Verdict holds no stop. Quash keeps its
// stop: its search exiles the spell's namesakes whether or not the spell
// can be countered, so it is left undeclared.

const (
	oracleManaLeak = "c61fe162-2202-4e56-9ba0-393547f9875f"
	oracleQuash    = "255131a2-616c-4c8d-a36a-14e5b5ab345e"
)

func TestAnswersNowDeclaredCounterAtAnUncounterableSpell(t *testing.T) {
	g, me, _, _, _, verdict := uncounterableBoard(t)
	leak := handCard(me, game.Card{Name: "Mana Leak", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleManaLeak})
	if got := ownStackVerdict(t, g, me, leak, legal.KindCast, verdict); got != "false" {
		t.Errorf("Mana Leak at an opponent's Supreme Verdict: answers_now %s, want false", got)
	}
	quash := handCard(me, game.Card{Name: "Quash", TypeLine: "Instant", ManaCost: "{2}{U}{U}", OracleID: oracleQuash})
	if got := ownStackVerdict(t, g, me, quash, legal.KindCast, verdict); got != "absent" {
		t.Errorf("Quash at an opponent's Supreme Verdict: answers_now %s, want absent", got)
	}
}
