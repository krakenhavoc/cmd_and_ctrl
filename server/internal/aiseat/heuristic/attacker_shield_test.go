package heuristic

import "testing"

// Hullbreaker Horror's trigger with Aurelia, 9/8 and hexproof from Mask of
// Avacyn, attacking the bot, and Shimmer Myr still to cast.
func TestTheBounceStripsTheAttackersHexproofFirst(t *testing.T) {
	const id, pick = "judged-bdabb941-2506-s1", "target nonland permanent targeting "
	const mask, sword = "Mask of Avacyn", "Sword of Hearth and Home"
	if got := pickedLabel(t, DefaultConfig(), id); got != pick+mask {
		t.Errorf("bounced %q, want %s", got, mask)
	}
	if got := pickedLabel(t, switchedOff(func(c *Config) { c.StripAttackerShield = false }), id); got != pick+sword {
		t.Errorf("with StripAttackerShield off bounced %q, want %s as played", got, sword)
	}
	// Guards: nothing left to cast this turn, or Aurelia attacking nobody.
	in := loadStrengthPosition(t, id)
	seatOf(t, &in, in.Seat.String()).Hand.Cards = nil
	if got := decidedLabel(t, DefaultConfig(), in); got != pick+sword {
		t.Errorf("with an empty hand bounced %q, want %s as before", got, sword)
	}
	in = loadStrengthPosition(t, id)
	permanentNamed(t, &in, "Aurelia, the Law Above").AttackingTarget = ""
	if got := decidedLabel(t, DefaultConfig(), in); got != pick+sword {
		t.Errorf("with Aurelia at home bounced %q, want %s as before", got, sword)
	}
}
