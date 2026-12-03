package game

// mode_memory_reset.go — "all modes reset and can be chosen again" (Yet
// Another Night in Vegas, S82 gap7 f081, #6479). ADR 0097's memory is
// per ability of one object; a reset forgets everything that ability has
// chosen, so every option is on offer again from the next choice.

// ResetModesChosenForEffect forgets the options `ab` has chosen under a
// "hasn't been chosen" restriction, whatever its scope. An ability naming
// nothing, or an object that has since left (a new object remembers
// nothing, CR 400.7), is left alone. It does not touch a prompt already
// open for another instance of the same ability: that one was narrowed
// when it opened, and only the choices made after the reset are free again.
//
// Caller must hold g.mu in write mode (a resolution frame).
func (g *Game) ResetModesChosenForEffect(ab ModeAbility) {
	if ab.IsZero() {
		return
	}
	if c := g.modeMemoryCardLocked(ab); c != nil && c.ModesChosen != nil {
		delete(c.ModesChosen, ab.Label)
	}
	if g.TurnTally.ModesChosen != nil {
		delete(g.TurnTally.ModesChosen, ObjectTallyKey(ab.Source, ab.Epoch, ab.Label))
	}
}
