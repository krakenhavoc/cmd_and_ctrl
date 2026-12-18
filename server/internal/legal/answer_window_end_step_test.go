package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_end_step_test.go is #6860 (ADR 0009's amendment of
// 2026-12-18): at an opponent's end step with an empty stack, a cast
// that declares makes_blocker matches. An activation that declares it
// does not, nor does the cast at the seat's own end step or with an
// opponent's spell on the stack that threatens nothing of the seat's.
func TestAnswersNowMakesBlockerCastAtAnOpponentsEndStep(t *testing.T) {
	alarm := game.Card{Name: "Raise the Alarm", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oracleRaiseTheAlarmSP}
	opt := game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO}
	for _, tc := range []struct {
		name       string
		offset     int
		step       game.Step
		oppSpell   bool
		cast, rows bool
	}{
		{"an opponent's empty end step", 2, game.StepEnd, false, true, false},
		{"an opponent's end step with their Opt on the stack", 2, game.StepEnd, true, false, false},
		{"an opponent's empty postcombat main", 2, game.StepPostcombatMain, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			lands(b.g, b.seat, "Plains", "Plains", 2)
			id := handCard(b.seat, alarm)
			advanceTo(t, b.g, tc.step)
			if tc.oppSpell {
				pushSpellAW(b.g, b.active, opt)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Raise the Alarm", id, legal.KindCast, verdict(tc.cast))
			wantVerdict(t, moves, "makes_blocker row", b.rows[game.AnswerMakesBlocker], legal.KindActivate, verdict(tc.rows))
		})
	}
}
