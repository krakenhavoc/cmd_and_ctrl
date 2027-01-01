package heuristic

import (
	"strings"
	"testing"
)

// Seed 20110301 (data201), round 6, seq 837: atraxa-superfriends' own
// Oko +1 is on the stack at Baneslayer Angel. With the switch off Beast
// Within goes at the same Angel above it, as it did in the game.
func TestNoRemovalAboveTheBotsOwnOkoAtThatPermanent(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data201-beast-within-above-oko.json.gz")
	const angel = "targeting Baneslayer Angel"
	if got := windowPick(t, in, noActivatedRemoval); !strings.HasSuffix(got, angel) {
		t.Errorf("with the switch off chose %q, want %q", got, angel)
	}
	if got := windowPick(t, in, nil); strings.HasSuffix(got, angel) {
		t.Errorf("chose %q above the bot's own Oko +1 at the Angel", got)
	}
}

// Round 7, seq 1055: an opponent's Oko +1 is turning Angel of Invention
// into an Elk, but the Angel carries two +1/+1 counters, so the Elk is a
// 5/5 and stays a pick worth removing: Withering Torment still goes at it.
func TestRemovalStillTakesAnElkWithCounters(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data201-torment-above-oko.json.gz")
	const angel = "targeting Angel of Invention"
	for _, off := range []func(*Config){noActivatedRemoval, nil} {
		if got := windowPick(t, in, off); !strings.HasSuffix(got, angel) {
			t.Errorf("chose %q, want %q", got, angel)
		}
	}
}

// The read is no stronger than the text: an Elk pick with +1/+1 counters
// stays a live pick, and so does every permanent the +1 doesn't target.
func TestElkDoomsOnlyItsBarePick(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data201-beast-within-above-oko.json.gz")
	st := New().newState(in)
	var target string
	for i := range in.View.StackItems {
		if it := &in.View.StackItems[i]; it.Kind == "activated" {
			target = it.Targets[0].ID
		}
	}
	if target == "" {
		t.Fatal("no Oko +1 on the stack")
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if !st.isOpponent(c.Controller) {
			continue
		}
		if got, want := st.doomedOnStack(c, true, true), c.InstanceID == target; got != want {
			t.Errorf("%s doomed %v, want %v", c.Name, got, want)
		}
	}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == target {
			c.Counters = map[string]int{"+1/+1": 2}
		}
	}
	st = New().newState(in)
	if st.doomedOnStack(st.bf[target], true, true) {
		t.Error("a pick with +1/+1 counters read as doomed")
	}
}
