package game

import "github.com/google/uuid"

// power_damage_footprint_8684.go — two more readings of "deals damage
// equal to its power to each opponent" (#8684), beside the live source's
// AmountFromSourcePower (source_power_damage_footprint.go, #8659).

// footprintDepartedSourcePowerLocked is the amount of an
// AmountFromDepartedSourcePower step: the power the item's source had as it
// left the battlefield, read off the triggering object's last-known
// record (CR 608.2h). The object is gone, so nothing another item of the
// batch does can change that number, and the step reads no
// characteristics (AmountFromSubject reads a departed subject the same
// way). It refuses an item whose triggering object is not its source, a
// source still on the battlefield as that object, a record the engine
// doesn't hold, a replacement on the board that changes damage, and a
// power that isn't above zero (no damage is dealt, which the step's emits
// do not say).
//
// Caller must hold g.mu.
func (g *Game) footprintDepartedSourcePowerLocked(t *StackItem) (int, bool) {
	if t.Trigger == nil || t.Trigger.Object == nil || t.Trigger.Object.ID != t.SourceCardID {
		return 0, false
	}
	ref := t.Trigger.Object.Ref()
	if c := findBattlefieldCard(g, ref.ID); c != nil && c.ObjectEpoch == ref.Epoch {
		return 0, false
	}
	info, ok := g.lastKnownPermanentLocked(ref)
	if !ok || info.Power <= 0 || g.damageReplacedOnBoardLocked() {
		return 0, false
	}
	return info.Power, true
}

// footprintSubjectPowerLocked is the dealer and amount of a
// SubjectDealsByPower step: the creature the triggering event names deals
// damage equal to its power through the layers as the item resolves. So
// the step reads that creature and its characteristics, as
// FootprintSubjectDamagesTarget reads an entering creature's power: a pump
// or a counter on it in the same batch still asks. It refuses a subject
// that is not the same object on the battlefield it was as the trigger was
// put on the stack, one that isn't a creature, a power that isn't above
// zero, and a board with a replacement that changes damage.
//
// Caller must hold g.mu.
func (g *Game) footprintSubjectPowerLocked(a *triggerAccess, t *StackItem) (uuid.UUID, int, bool) {
	if t.Trigger == nil {
		return uuid.Nil, 0, false
	}
	id := t.Trigger.Event.CardID
	c := findBattlefieldCard(g, id)
	if c == nil || !c.IsCreature() {
		return uuid.Nil, 0, false
	}
	if o := t.Trigger.Object; o != nil && (o.ID != id || o.Epoch != c.ObjectEpoch) {
		return uuid.Nil, 0, false
	}
	if g.damageReplacedOnBoardLocked() {
		return uuid.Nil, 0, false
	}
	a.reads[id] = true
	a.charReads = true
	a.boardReads = a.boardReads || g.boardChangesTypesLocked()
	n := c.CurrentPower()
	if n <= 0 {
		return uuid.Nil, 0, false
	}
	return id, n, true
}

// footprintDepartedSubjectPowerLocked is the amount of an
// AmountFromDepartedSubjectPower step: the power the permanent the
// triggering event names had as it left the battlefield (CR 608.2h,
// Infested Thrinax, #10216), read as effects.DepartedCreaturePower reads it.
// It refuses an item with no triggering exit, and a card that is on the
// battlefield again, which the body would read live.
//
// Caller must hold g.mu.
func (g *Game) footprintDepartedSubjectPowerLocked(t *StackItem) (int, bool) {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB || t.Trigger.Event.CardID == uuid.Nil {
		return 0, false
	}
	id := t.Trigger.Event.CardID
	if findBattlefieldCard(g, id) != nil {
		return 0, false
	}
	recs := g.lastKnownPermanents[id]
	if len(recs) == 0 {
		return 0, true
	}
	return recs[len(recs)-1].Power, true
}
