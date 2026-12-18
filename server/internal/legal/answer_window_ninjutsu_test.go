package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_ninjutsu_test.go is #6941 (ADR 0009's amendment of
// 2026-12-18): a ninjutsu activation matches in the declare blockers step
// while the seat controls an unblocked attacker, the one window the
// keyword is for. Its row declares `survive` (ADR 0142's retag), which
// matches there only for a blocked or blocking creature, so the move used
// to carry false and smart auto-pass passed the step.

// declaredNinjutsu is ninjutsuCard as the catalog builds it
// (effects.Ninjutsu): the Ninjutsu flag and the `survive` purpose.
func declaredNinjutsu(name, cost string, ninjutsu bool) game.Card {
	c := ninjutsuCard(name, cost)
	c.ActivatedAbilities[0].Ninjutsu = ninjutsu
	c.ActivatedAbilities[0].Purpose = game.Purpose{Answers: game.AnswerSurvive}
	return c
}

func TestAnswersNowNinjutsuWithAnUnblockedAttacker(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ninjutsu bool
		want     bool
	}{
		// The keyword's row: the step it exists for.
		{"a ninjutsu row", true, true},
		// The same cost and purpose without the keyword keeps the
		// table's survive row: nothing of the seat's is blocked.
		{"a survive row that is not ninjutsu", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTable(t)
			active := g.Seats[g.Turn.ActiveSeat]
			clearHand(active)
			battlefieldCard(g, active, basic("Island", "Island"))
			battlefieldCard(g, active, basic("Island2", "Island"))
			attacker := battlefieldCard(g, active, vanillaAttacker("Sneaky Rat"))
			ninja := handCard(active, declaredNinjutsu("Ninja of the Deep Hours", "{1}{U}", tc.ninjutsu))

			advanceTo(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(attacker, g.Seats[1].ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
			advanceTo(t, g, game.StepDeclareBlockers)
			givePriority(g, active)
			wantVerdict(t, legal.EnumerateFor(g, active.ID), tc.name, ninja, legal.KindActivate, verdict(tc.want))
		})
	}
}
