package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// helpful_cast_pick_internal_test.go is judged52's
// Config.HelpfulCastSparesOpponents (#7713).

func helpfulPick(t *testing.T, id string, cfg Config) string {
	t.Helper()
	in := loadStrengthPosition(t, id)
	d, err := NewWithConfig(cfg).Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label + " — " + d.Reason
}

// judged-f6ec5581-1390-s1: Presumed Dead with opponents' creatures and the
// bot's own on offer. It went at heuristic3's Radiant Essence at +5.87.
func TestPresumedDeadIsNoRemovalAtAnOpponentsCreature(t *testing.T) {
	const id = "judged-f6ec5581-1390-s1"
	got := helpfulPick(t, id, DefaultConfig())
	if !strings.HasPrefix(got, "Pass priority") && !strings.HasPrefix(got, "Cast Presumed Dead targeting Savanti Romero") {
		t.Errorf("switch on: %s; want a pass or the bot's own Savanti", got)
	}
	off := DefaultConfig()
	off.HelpfulCastSparesOpponents = false
	if got := helpfulPick(t, id, off); !strings.HasPrefix(got, "Cast Presumed Dead targeting Radiant Essence") {
		t.Errorf("switch off: %s; want the old pick at Radiant Essence", got)
	}
}

// judged-af90e39f-506-s2: Gigantiform with no creature of the bot's own;
// it went on heuristic1's Delighted Halfling over Mind Stone.
func TestGigantiformStaysOffAnOpponentsCreature(t *testing.T) {
	const id = "judged-af90e39f-506-s2"
	if got := helpfulPick(t, id, DefaultConfig()); strings.HasPrefix(got, "Cast Gigantiform") {
		t.Errorf("switch on: %s; want no Gigantiform on an opponent's creature", got)
	}
	off := DefaultConfig()
	off.HelpfulCastSparesOpponents = false
	if got := helpfulPick(t, id, off); !strings.HasPrefix(got, "Cast Gigantiform targeting Delighted Halfling") {
		t.Errorf("switch off: %s; want the old Gigantiform on the Halfling", got)
	}
}

// helpsItsPick reads only a statement whose every answer helps its pick.
func TestHelpsItsPickReadsOnlyHelpfulStatements(t *testing.T) {
	for _, c := range []struct {
		answers []string
		want    bool
	}{
		{[]string{"survive", "pump"}, true},
		{[]string{"pump"}, true},
		{[]string{"pump", "remove"}, false},
		{[]string{"protect"}, false},
		{[]string{"value"}, false},
		{nil, false},
	} {
		pv := purposeWithAnswers(c.answers)
		if got := helpsItsPick(pv); got != c.want {
			t.Errorf("helpsItsPick(%v) = %v, want %v", c.answers, got, c.want)
		}
	}
}

func purposeWithAnswers(a []string) *protocol.PurposeView {
	if a == nil {
		return &protocol.PurposeView{}
	}
	return &protocol.PurposeView{Answers: &a}
}
