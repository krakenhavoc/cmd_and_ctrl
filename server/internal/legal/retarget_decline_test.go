package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// retarget_decline_test.go — #10009: a CR 115.7 prompt that may be left
// alone offers "leave the target unchanged" as its AlwaysLegal answer,
// so a seat whose picks the engine refuses falls back on it instead of
// holding the table (judged130, seed 13010100: three refused Deflecting
// Swat picks and the window left open). The relation walk is the
// exception: its decline re-checks the rest of the list, so it is not
// promised there.

func retargetDecline(moves []legal.Move) *legal.Move {
	for i := range moves {
		if strings.HasSuffix(moves[i].Label, ": leave the target unchanged") {
			return &moves[i]
		}
	}
	return nil
}

func TestRetargetDeclineIsAlwaysLegal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		policy game.RetargetPolicy
		next   bool
		want   bool
	}{
		{"choose new targets", game.RetargetChooseNew, false, true},
		{"change all", game.RetargetChangeAll, true, true},
		{"relation walk", game.RetargetChooseNew, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTable(t)
			me, them := g.Seats[0], g.Seats[1]
			a := battlefieldCard(g, them, creature("Grizzly Bears", "{1}{G}", 2, 2))
			pc := game.PendingChoice{
				Kind:             game.PendingChoiceRetarget,
				Chooser:          me.ID,
				Count:            1,
				Reason:           "Deflecting Swat — choose a new target",
				PickTargetCards:  []uuid.UUID{a},
				PickTargetMin:    0,
				PickTargetMax:    1,
				RetargetItem:     uuid.New(),
				RetargetPolicy:   tc.policy,
				RetargetOptional: true,
			}
			if tc.next {
				pc.RetargetNext = []game.TargetRef{{Kind: game.TargetCard, ID: a}}
			}
			g.WithWriteLock(func() { g.QueueChoiceForEffect(pc) })
			moves := legal.EnumerateFor(g, me.ID)
			d := retargetDecline(moves)
			if d == nil {
				t.Fatalf("no decline among %v", labels(moves))
			}
			if d.AlwaysLegal != tc.want {
				t.Errorf("decline AlwaysLegal = %v, want %v", d.AlwaysLegal, tc.want)
			}
			for _, m := range moves {
				if m.AlwaysLegal && m.Label != d.Label {
					t.Errorf("only the decline may be AlwaysLegal, also %q", m.Label)
				}
			}
		})
	}
}

// A mandatory change has no decline, so nothing is promised.
func TestMandatoryRetargetHasNoAlwaysLegalAnswer(t *testing.T) {
	g := newTable(t)
	me, them := g.Seats[0], g.Seats[1]
	a := battlefieldCard(g, them, creature("Grizzly Bears", "{1}{G}", 2, 2))
	g.WithWriteLock(func() {
		g.QueueChoiceForEffect(game.PendingChoice{
			Kind: game.PendingChoiceRetarget, Chooser: me.ID, Count: 1, Reason: "Bolt Bend",
			PickTargetCards: []uuid.UUID{a}, PickTargetMin: 1, PickTargetMax: 1,
			RetargetItem: uuid.New(), RetargetPolicy: game.RetargetChangeOne,
		})
	})
	moves := legal.EnumerateFor(g, me.ID)
	if retargetDecline(moves) != nil {
		t.Fatal("a mandatory change offers a decline")
	}
	for _, m := range moves {
		if m.AlwaysLegal {
			t.Errorf("%q is marked AlwaysLegal", m.Label)
		}
	}
}
