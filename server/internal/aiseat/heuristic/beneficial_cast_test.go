package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9675: a spell whose clause is declared Beneficial goes on the bot's own
// creature, then at a team table its teammate's, and never on an
// opponent's.
func TestACounterSpellHelpsTheTeammateBeforeAnOpponent(t *testing.T) {
	const name = "Cast Expanded Anatomy targeting "
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	mates := creature(cardID(3), 1, "Serra Angel", 4, 4)
	theirs := creature(cardID(4), 2, "Craw Wurm", 6, 4)
	off := heuristic.DefaultConfig()
	off.CastReadsBeneficialClause = false
	for _, tc := range []struct {
		label string
		cfg   heuristic.Config
		board []protocol.CardView
		want  string
	}{
		{"every side", heuristic.DefaultConfig(), []protocol.CardView{theirs, mates, mine}, name + "Edgar Markov"},
		{"no creature of its own", heuristic.DefaultConfig(), []protocol.CardView{theirs, mates}, name + "Serra Angel"},
		{"only an opponent's", heuristic.DefaultConfig(), []protocol.CardView{theirs}, "Pass priority"},
		{"switch off", off, []protocol.CardView{theirs, mates, mine}, name + "Craw Wurm"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			spell := protocol.CardView{InstanceID: cardID(90), Name: "Expanded Anatomy", TypeLine: "Sorcery — Lesson", ManaCost: "{3}", Owner: seatID(0).String(), Controller: seatID(0).String(),
				LegalTargets: &protocol.LegalTargetsView{Cards: []string{mine.InstanceID, mates.InstanceID, theirs.InstanceID}, Min: 1, Max: 1, Beneficial: true}}
			seats := teamSeats(30, 30)
			withHand(spell)(&seats[0])
			moves := []legal.Move{passMove(0)}
			for _, c := range tc.board {
				moves = append(moves, castMove(t, 0, spell.InstanceID, name+c.Name, cardTarget(c.InstanceID)))
			}
			in := input(0, newView(seats, withBattlefield(tc.board...), withTurn(6, 0, "postcombat_main")), moves...)
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(tc.cfg), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}
