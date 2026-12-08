package game

import "github.com/google/uuid"

// dice_visit_phase.go — "Choose target creature that hasn't been phased out
// with this Attraction. That creature phases out until you roll a 3 or less
// while rolling to visit your Attractions." (Ferris Wheel, #6479 S9-03; CR
// 702.26, 701.52a.)
//
// The phase-out is off the untap step's clock (CR 502.1), like Unyaro's
// "until a player planeswalks": the permanent carries the player and the
// number (Card.PhaseInOnVisitRollBy, PhaseInOnVisitRollAtMost), and the
// roll to visit (rollToVisitSettled) phases it in as soon as that player's
// result is at most the number, before the visits it lights up.
//
// "Hasn't been phased out with this Attraction" is read off the game's
// log: the phase-out event names the Attraction with its object epoch
// (Event.CauseSource) and carries the creature's (Event.Amount), so a new
// object of either has never been phased out with the other (CR 400.7).

// PhaseOutUntilVisitRollForEffect phases out the named permanents and
// everything attached to them (CR 702.26g) until `player` rolls `atMost`
// or less while rolling to visit their Attractions, as `cause`'s effect. A
// named permanent not on the battlefield is skipped.
//
// Caller must hold g.mu (write).
func (g *Game) PhaseOutUntilVisitRollForEffect(cause ObjectRef, player uuid.UUID, atMost int, ids ...uuid.UUID) {
	if player == uuid.Nil {
		return
	}
	ref := cause
	g.phaseOutLocked(cause.ID, ids, phaseOutOptions{UntilVisitRollBy: player, UntilVisitRollAtMost: atMost, Cause: &ref})
}

// PhasedOutWithForEffect reports whether the permanent `id`, as the object
// it is now, has been phased out by `cause`'s effect this game.
//
// Caller must hold g.mu.
func (g *Game) PhasedOutWithForEffect(cause ObjectRef, id uuid.UUID) bool {
	epoch, ok := g.permanentEpochLocked(id)
	if !ok {
		return false
	}
	for _, ev := range g.Events {
		if ev.Kind == EventPhaseOut && ev.CardID == id && ev.CauseSource != nil && *ev.CauseSource == cause && ev.Amount == epoch {
			return true
		}
	}
	return false
}

// endVisitRollPhaseOutsLocked phases in every permanent phased out until
// `player` rolls `result` or less while rolling to visit.
//
// Caller must hold g.mu (write).
func (g *Game) endVisitRollPhaseOutsLocked(player uuid.UUID, result int) {
	if g.PhasedOut == nil {
		return
	}
	var in []uuid.UUID
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		if c.PhaseInOnVisitRollBy == player && !c.PhasedOutIndirect && result <= c.PhaseInOnVisitRollAtMost {
			in = append(in, c.InstanceID)
		}
	}
	if len(in) == 0 {
		return
	}
	g.sweepPhaseInBarsLocked()
	g.phaseInLocked(g.withIndirectlyPhasedAttachmentsLocked(in))
}

// notPhasedOutWithSourceAdmits is NotPhasedOutWithSource's gate: true
// without the flag; with it, a candidate the source object never phased out.
//
// Caller must hold g.mu.
func (s *TargetSpec) notPhasedOutWithSourceAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.NotPhasedOutWithSource {
		return true
	}
	ref, ok := src.ObjectRef()
	if !ok || ref.ID == uuid.Nil {
		return true
	}
	return !g.PhasedOutWithForEffect(ObjectRef(ref), c.InstanceID)
}

// permanentEpochLocked is the object epoch of the permanent `id`, phased in
// or out.
//
// Caller must hold g.mu.
func (g *Game) permanentEpochLocked(id uuid.UUID) (int, bool) {
	for _, z := range []*Zone{g.Battlefield, g.PhasedOut} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == id {
				return z.Cards[i].ObjectEpoch, true
			}
		}
	}
	return 0, false
}
