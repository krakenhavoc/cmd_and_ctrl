package heuristic

import (
	"strings"
	"testing"
)

// #7973 (data74, seed 7407302, turn 6): at 12 life with no creature, the
// bot put Inscription of Abundance's two +1/+1 counters on seat 0's
// attacking Hakbal at +17.54, priced as removal at the attacker.
func TestInscriptionCountersAreNoRemovalAtAnAttacker(t *testing.T) {
	const id = "help-opp-6d88a5c5-1025-s3"
	if got := helpfulPick(t, id, DefaultConfig()); strings.HasPrefix(got, "Cast Inscription of Abundance (Put two +1/+1 counters") {
		t.Errorf("switch on: %s; want no counters on an opponent's creature", got)
	}
	off := DefaultConfig()
	off.GiftPicksSaveNothing = false
	if got := helpfulPick(t, id, off); !strings.HasPrefix(got, "Cast Inscription of Abundance (Put two +1/+1 counters on target creature) targeting Hakbal") {
		t.Errorf("switch off: %s; want the old counters on Hakbal", got)
	}
}

// Guard: the switch changes nothing in a window with no Beneficial clause
// (judged52's Presumed Dead, whose helpful statement is priced as before).
func TestGiftAttackerSaveLeavesOtherWindowsAlone(t *testing.T) {
	const id = "judged-f6ec5581-1390-s1"
	off := DefaultConfig()
	off.GiftPicksSaveNothing = false
	if on, o := helpfulPick(t, id, DefaultConfig()), helpfulPick(t, id, off); on != o {
		t.Errorf("Presumed Dead: %q with the switch, %q without; want the same", on, o)
	}
}
