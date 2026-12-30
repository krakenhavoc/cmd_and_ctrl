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

// EventDamageForEffect is how much damage a triggered item on the stack
// deals to each target whose clause declares that it is the triggering
// event's amount (TargetPurpose.DamageIsEventAmount, #10231): Brash
// Taunter's "it deals that much damage to target opponent", with the
// total its batch was dealt (AtBatchEnd). It is the number the trigger
// resolves with, read off the item's TriggerContext. 0 for a spell or
// an activated item, for a row that declares no such clause or can't be
// found, and when the event carries no amount.
func (s *StackItem) EventDamageForEffect() int {
	if s == nil || s.Kind != StackItemTriggered || s.Trigger == nil || s.Trigger.Event.Amount <= 0 {
		return 0
	}
	p, ok := s.AbilityPurpose(nil)
	if !ok {
		return 0
	}
	for _, e := range p.Targets.List() {
		if e.DamageIsEventAmount {
			return s.Trigger.Event.Amount
		}
	}
	return 0
}
