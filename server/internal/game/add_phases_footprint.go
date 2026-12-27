package game

import "slices"

// add_phases_footprint.go — #8721: "after this phase, there is an
// additional combat phase" (Moraug, Fury of Akoum's landfall) had no
// footprint, so every batch it joined asked.

// FootprintAddPhases: additional phases are added to this turn after an
// anchor (effects.AddPhases, AddPhasesForEffect), with at most a delayed
// trigger bound to the first added combat ("at the beginning of that
// combat, untap all creatures you control"). Phases names the anchor,
// the phases and that trigger's body. It changes only the turn's plan,
// which no other described step reads, and the delayed trigger waits
// for that combat. Two such steps conflict unless they add the same
// thing for the same player: the most recently added phase comes first
// (CR 500.8), so two different additions run in an order the batch
// decides. It emits EventPhasesAdded.
const FootprintAddPhases FootprintKind = "add_phases"

// addPhasesStep adds a FootprintAddPhases step to a.
func addPhasesStep(a *triggerAccess, s FootprintStep) bool {
	if s.Phases == "" {
		return false
	}
	a.phases = append(a.phases, s.Phases)
	a.emit(EventPhasesAdded)
	return true
}

// phasesConflict reports two items that both add phases, unless both add
// the same ones, bound to the same delayed trigger, for the same player:
// two Moraug triggers add two combats, each with its own untap, which
// are interchangeable whichever is added first.
func phasesConflict(a, b *triggerAccess) bool {
	if len(a.phases) == 0 || len(b.phases) == 0 {
		return false
	}
	return a.controller != b.controller || !slices.Equal(a.phases, b.phases)
}
