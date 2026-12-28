package game

import (
	"slices"

	"github.com/google/uuid"
)

// cycle_trigger.go is the read behind ActivatedAbilityView.CycleTrigger
// (#8753): which of a card's own triggers cycling it from the hand sets
// off, known before it is cycled.
//
// "When you cycle this card" triggers from the graveyard as the card is
// discarded for the cost (CR 702.29c), so the trigger is a row of the same
// card with nothing on the cycling row to say so.

// OwnCycleTriggerForEffect is the one triggered ability of hand card c that
// cycling it with row ab sets off, and false when ab is no cycling row, no
// row of c's answers, or two do. A row that watches other cards being
// cycled does not count: the row's own condition is asked about c itself.
// Nor does one with modes or with a clause built from the event, which has
// no one clause to read before the event.
//
// Pure. Caller must hold g.mu.
func (g *Game) OwnCycleTriggerForEffect(player uuid.UUID, c Card, ab ActivatedAbilityShape) (TriggeredAbility, bool) {
	if !ab.Cycling || !ab.Cost.DiscardSelf {
		return TriggeredAbility{}, false
	}
	// As harvested: the discarded card is its owner's in the graveyard.
	src := c
	src.Controller = player
	ev := Event{Kind: EventCycle, CardID: c.InstanceID, Actor: player, Source: c.InstanceID}
	var found TriggeredAbility
	n := 0
	for _, t := range triggersOf(&src) {
		if !slices.Contains(t.Watches, EventCycle) || !slices.Contains(t.Zones, ZoneGraveyard) {
			continue
		}
		if t.AppliesTo != nil && !t.AppliesTo(ev, &src, src.Effective(), g) {
			continue
		}
		found = t
		n++
	}
	if n != 1 || found.Modes != nil || found.TargetsFrom != nil {
		return TriggeredAbility{}, false
	}
	return found, true
}

// CycleTriggerClauseForEffect is the target clause of cycle trigger t as it
// reads before the cycling's X is announced, nil when it has none. "With
// mana value X", X being the cycling's (Webstrike Elite), admits nothing
// until the event has fired, so it is handed back as a clause bounded by an
// announced X: its legal set is every candidate the clause could take, and
// its view carries each one's mana value.
func CycleTriggerClauseForEffect(t TriggeredAbility) *TargetSpec {
	spec := t.Targets
	if spec == nil || !spec.ManaValueEqualsEventAmount && !spec.ManaValueAtMostEventAmount {
		return spec
	}
	cp := *spec
	cp.ManaValueEqualsX, cp.ManaValueAtMostX = cp.ManaValueEqualsEventAmount, cp.ManaValueAtMostEventAmount
	cp.ManaValueEqualsEventAmount, cp.ManaValueAtMostEventAmount = false, false
	return &cp
}
