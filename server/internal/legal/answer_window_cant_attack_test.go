package legal_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_cant_attack_test.go is #6861: Endbringer's "{C}, {T}:
// Target creature can't attack or block this turn." declares restrict,
// so smart auto-pass stops at an opponent's upkeep, before attackers are
// declared, where the activation still does something. At an opponent's
// end step it is no answer: the turn's attacks are over.

const oracleEndbringerAW = "db1ea6e0-4076-49dd-92f7-7e6d7eb65a27"

func TestAnswersNowEndbringerStopsAnAttackerAtAnOpponentsUpkeep(t *testing.T) {
	for _, tc := range []struct {
		step game.Step
		want bool
	}{
		{game.StepUpkeep, true},
		{game.StepEnd, false},
	} {
		t.Run(string(tc.step), func(t *testing.T) {
			// Two seats after the starting player: an opponent of
			// whoever is active at the next upkeep and at this end step.
			b := newKindBoard(t, 2, false)
			endbringer := battlefieldCard(b.g, b.seat, game.Card{Name: "Endbringer", TypeLine: "Creature — Eldrazi",
				ManaCost: "{5}{C}", Power: 5, Toughness: 5, OracleID: oracleEndbringerAW})
			advanceTo(t, b.g, tc.step)
			b.g.WithWriteLock(func() { b.seat.ManaPool.AddMana(game.ManaToken{Color: "C"}) })
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			var restrict []legal.Move
			for _, m := range movesFrom(moves, endbringer, legal.KindActivate) {
				if strings.Contains(m.Label, "can't attack") {
					restrict = append(restrict, m)
				}
			}
			if len(restrict) == 0 {
				t.Fatalf("Endbringer offered no can't-attack activation: %v", labels(moves))
			}
			for _, m := range restrict {
				if verdictString(m.AnswersNow) != verdictString(verdict(tc.want)) {
					t.Errorf("answers_now %s, want %v (%s)", verdictString(m.AnswersNow), tc.want, m.Label)
				}
			}
		})
	}
}
