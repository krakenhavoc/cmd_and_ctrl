package game

// PickTargetDamageForEffect is how much damage the trigger behind a
// pick_target prompt deals to the pick the prompt asks for, when the
// clause declares that it is the triggering event's amount
// (TargetPurpose.DamageIsEventAmount, #9418): Boros Reckoner's "it deals
// that much damage to any target". 0 for every other prompt, for a modal
// ability, and when the event carries no amount.
func PickTargetDamageForEffect(c *PendingChoice) int {
	if c == nil || c.Kind != PendingChoicePickTarget || c.pickTargetResume == nil {
		return 0
	}
	f := c.pickTargetResume
	if f.modeSpec != nil || f.step < 0 || f.step >= len(f.steps) {
		return 0
	}
	slot := f.steps[f.step].Slot
	for _, e := range f.ability.Purpose.Targets.List() {
		if e.Slot == slot && e.DamageIsEventAmount {
			return max(f.tc.Event.Amount, 0)
		}
	}
	return 0
}
