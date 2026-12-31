package game

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// loop_recording_damage_test.go — #10420 (eng25 soak, seed 2512310060):
// a recorded loop that marks damage on a permanent each time round said
// "no net change". The CR 732.2a closure check rightly lets damage
// differ (it is not part of the loop signature), so the proposal's net
// change is what tells the other seats their creature is being chipped
// down (CR 732.2b: they accept or shorten knowing what it does). The
// cycle detector already counted it ("damage +1", loopVecLocked); the
// recorder's totals did not.

// pushPingAbility puts an ability of controller's on the stack that, as
// it resolves, marks 1 damage on victim.
func pushPingAbility(g *Game, controller *Player, victimID uuid.UUID) {
	pushAbilityItem(g, StackItemActivated, controller.ID, uuid.Nil, "ping", func(g *Game, it *StackItem) error {
		if c, ok := g.battlefieldCardLocked(victimID); ok {
			c.DamageMarked++
		}
		return nil
	})
}

func TestARecordedLoopCountsTheDamageItMarks(t *testing.T) {
	g, me, opp := loopGame(t)
	victim := pushKeywordCreature(t, g, g.Seats[1], 1, 20)
	if err := g.StartLoopRecording(me); err != nil {
		t.Fatal(err)
	}
	loopStep(t, g, me, "activate_ability", func() error { pushPingAbility(g, g.Seats[0], victim); return nil })
	loopStep(t, g, me, "pass_priority", g.PassPriority)
	loopStep(t, g, opp, "pass_priority", g.PassPriority)
	if err := g.StopLoopRecording(me); err != nil {
		t.Fatal(err)
	}
	if st := loopStatus(g); st != LoopStatusReady {
		t.Fatalf("status %q, want ready (log %v)", st, loopLogLines(g))
	}
	lines := loopLogLines(g)
	last := lines[len(lines)-1]
	if strings.Contains(last, "no net change") || !strings.Contains(last, "damage +1") {
		t.Errorf("ready line %q: want the opponent's damage +1", last)
	}
	if got := g.LoopNetText(g.CurrentLoopRecording(), 3); !strings.Contains(got, "damage +3") {
		t.Errorf("net text for three times %q, want damage +3", got)
	}
}
