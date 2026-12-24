package heuristic

import "testing"

const nellyAnya = "judged-0e3d04db-1640-s1"

func noLeaving(c *Config) { c.PickSkipsLeavingOwner = false }

// Anya, 7/7 flying, attacks a seat at 5 life with no flier: Nelly Borca's
// suspect at that seat's Satya is a pick that leaves the game with it.
func TestASuspectSkipsThePlayerTheAttackKills(t *testing.T) {
	const pick = "target creature targeting "
	if got := pickedLabel(t, DefaultConfig(), nellyAnya); got == pick+"Satya, Aetherflux Genius" {
		t.Errorf("suspected %q, whose player dies this combat", got)
	}
	if got := pickedLabel(t, switchedOff(noLeaving), nellyAnya); got != pick+"Satya, Aetherflux Genius" {
		t.Errorf("with PickSkipsLeavingOwner off suspected %q, want Satya as played", got)
	}
	// Guard: at 8 life the seat lives through Anya, and Satya is the pick.
	in := loadStrengthPosition(t, nellyAnya)
	satya := permanentNamed(t, &in, "Satya, Aetherflux Genius")
	seatOf(t, &in, satya.Controller).Life = 8
	if got := decidedLabel(t, DefaultConfig(), in); got != pick+"Satya, Aetherflux Genius" {
		t.Errorf("at 8 life suspected %q, want Satya", got)
	}
}

// Guard: an untapped creature that could still block the lethal attack is
// worth taking out of the way.
func TestASuspectStillTakesTheBlockerOfALethalAttack(t *testing.T) {
	const id, want = "judged-c71bfd99-1792-s0", "target creature targeting Atraxa, Praetors' Voice"
	if got := pickedLabel(t, DefaultConfig(), id); got != want {
		t.Errorf("suspected %q, want %q", got, want)
	}
}
