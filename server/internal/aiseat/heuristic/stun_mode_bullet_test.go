package heuristic

import "testing"

// Constable Odo's "Tap target creature … Put two stun counters on it" at 2
// life: the prompt's key names the trigger, and only TargetModeLabel the
// bullet.
func TestAModalStunIsReadFromItsBullet(t *testing.T) {
	const pick = "target creature an opponent controls targeting "
	// #10034 (seen_drain_lethal.go): at 2 life both Raven of Fell Omens (2)
	// and Vein Ripper (4) drained the bot last round, so both carry the
	// lethal-engine floor and the old pick's tie breaks the other way. The
	// played line is read with that switch off too.
	off := switchedOff(func(c *Config) { c.StunReadsModeBullet = false; c.SeenDrainKills = false })
	if got := pickedLabel(t, DefaultConfig(), odoStun); got != pick+"Memory Guardian" {
		t.Errorf("stunned %q, want the flier whose attack is lethal next", got)
	}
	if got := pickedLabel(t, off, odoStun); got != pick+"Vein Ripper" {
		t.Errorf("with StunReadsModeBullet off stunned %q, want Vein Ripper as played", got)
	}
	// Guard: a bullet that also destroys is not a stun, and is priced as
	// before.
	in := loadStrengthPosition(t, odoStun)
	in.View.PendingChoices[0].TargetModeLabel = "Destroy target creature an opponent controls. Put a stun counter on another."
	offStun := switchedOff(func(c *Config) { c.StunReadsModeBullet = false })
	if on, was := decidedLabel(t, DefaultConfig(), in), decidedLabel(t, offStun, in); on != was {
		t.Errorf("the switch changed a destroy's target from %q to %q", was, on)
	}
}
