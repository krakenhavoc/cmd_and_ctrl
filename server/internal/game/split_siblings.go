package game

import (
	"slices"

	"github.com/google/uuid"
)

// split_siblings.go — "it finds both cards" (CR 712.21c) and "it finds all of
// those objects" (CR 730.3c): an effect that can find what a melded or merged
// permanent became as it left the battlefield finds every card of it, and does
// the same to each (#9409). Each card carries a link to the others
// (Card.SplitSiblings), so one that has moved on, such as a commander put into
// the command zone, does not hide the rest. A card's own next move ends its
// links: what it is after that is a new object (CR 400.7).

// linkSplitParts records on each card of a split permanent the others, as the
// objects they are where the split puts them.
func linkSplitParts(parts []Card) {
	for i := range parts {
		parts[i].SplitSiblings = nil
		for j := range parts {
			if j != i {
				parts[i].SplitSiblings = append(parts[i].SplitSiblings,
					ObjectRef{ID: parts[j].InstanceID, Epoch: parts[j].ObjectEpoch})
			}
		}
	}
}

// splitSiblingsLocked is the other cards of the permanent `ref` was part of
// that are still in a zone of kind `zone` where the split left them. `ref`
// itself may have moved on. A token is left out: it can't return
// (CR 111.8). Caller must hold g.mu.
func (g *Game) splitSiblingsLocked(ref ObjectRef, zone ZoneKind) []uuid.UUID {
	var zones []*Zone
	switch zone {
	case ZoneExile:
		zones = []*Zone{g.Exile}
	case ZoneGraveyard:
		for _, p := range g.Seats {
			if p != nil {
				zones = append(zones, p.Graveyard)
			}
		}
	}
	// A restore point older than SplitSiblings has only the carrier's link.
	var old ObjectRef
	if c, ok := g.LookupCardForEffect(ref.ID); ok && c.ObjectEpoch == ref.Epoch && len(c.SplitSiblings) == 0 {
		old = c.MeldSplitFrom
	}
	var out []uuid.UUID
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.InstanceID == ref.ID || c.IsToken() {
				continue
			}
			if slices.Contains(c.SplitSiblings, ref) || (old.ID == c.InstanceID && old.Epoch == c.ObjectEpoch) {
				out = append(out, c.InstanceID)
			}
		}
	}
	return out
}

// SplitSiblingsForEffect is splitSiblingsLocked for a card effect.
//
// Caller must hold g.mu.
func (g *Game) SplitSiblingsForEffect(ref ObjectRef, zone ZoneKind) []uuid.UUID {
	return g.splitSiblingsLocked(ref, zone)
}

// TrackedSiblingsForEffect is the other cards an effect returning `cardID`
// from `zone` finds with it. An exile return has the object it exiled. A
// graveyard return has it only when the resolving ability triggered on that
// permanent and does not target the card: one that targets or chooses a card
// in a graveyard means that card alone.
//
// Caller must hold g.mu.
func (g *Game) TrackedSiblingsForEffect(cardID uuid.UUID, zone ZoneKind) []uuid.UUID {
	c, ok := g.LookupCardForEffect(cardID)
	if !ok || (len(c.SplitSiblings) == 0 && c.MeldSplitFrom.ID == uuid.Nil) {
		return nil
	}
	if zone == ZoneGraveyard && !g.resolvingTracksLocked(&c) {
		return nil
	}
	return g.splitSiblingsLocked(ObjectRef{ID: cardID, Epoch: c.ObjectEpoch}, zone)
}

// resolvingTracksLocked reports whether the resolving item is a triggered
// ability whose event was the leaving of the permanent c was part of.
func (g *Game) resolvingTracksLocked(c *Card) bool {
	if !g.resolutionOpen || g.resolving == nil || g.resolving.item == nil {
		return false
	}
	it := g.resolving.item
	if it.Kind != StackItemTriggered || it.Trigger == nil ||
		slices.ContainsFunc(it.Targets, func(t TargetRef) bool { return t.ID == c.InstanceID }) {
		return false
	}
	left := it.Trigger.Event.CardID
	return left == c.InstanceID || slices.ContainsFunc(c.SplitSiblings, func(r ObjectRef) bool { return r.ID == left })
}

// withSplitSiblingsLocked is item with each pinned card target followed by the
// other cards of the permanent it was part of: a delayed "return it" finds
// them all, whether or not the pinned one is still there. The item itself is
// left as it was.
func (g *Game) withSplitSiblingsLocked(item *StackItem, pins []ObjectRef, zone ZoneKind) *StackItem {
	var targets []TargetRef
	found := false
	add := func(t TargetRef) {
		if !slices.ContainsFunc(targets, func(o TargetRef) bool { return o.Kind == t.Kind && o.ID == t.ID }) {
			targets = append(targets, t)
		}
	}
	for _, t := range item.Targets {
		add(t)
		epoch, pinned := pinnedEpoch(pins, t.ID)
		if t.Kind != TargetCard || !pinned {
			continue
		}
		for _, id := range g.splitSiblingsLocked(ObjectRef{ID: t.ID, Epoch: epoch}, zone) {
			found = true
			add(TargetRef{Kind: TargetCard, ID: id})
		}
	}
	if !found {
		return item
	}
	out := *item
	out.Targets = targets
	return &out
}

// StillThereOrSiblingForEffect is the card an effect tracking `ref` into a
// zone of kind `zone` acts on: `ref` itself while it is still that object
// there, otherwise the first card that left the battlefield with it and is.
// False when none is left.
//
// Caller must hold g.mu.
func (g *Game) StillThereOrSiblingForEffect(ref ObjectRef, zone ZoneKind) (uuid.UUID, bool) {
	if z := g.findCardZoneLocked(ref.ID); z != nil && z.Kind == zone {
		if c, ok := g.cardInZoneLocked(z, ref.ID); ok && c.ObjectEpoch == ref.Epoch {
			return ref.ID, true
		}
	}
	if ids := g.splitSiblingsLocked(ref, zone); len(ids) > 0 {
		return ids[0], true
	}
	return uuid.Nil, false
}

// WasCommanderForEffect is "if the sacrificed permanent was a commander" for a
// permanent that has just left the battlefield: true when `cardID` is a
// commander, or when a card that was merged or melded into that permanent is
// (CR 903.3b, 903.3c), wherever that card is by now.
//
// Caller must hold g.mu.
func (g *Game) WasCommanderForEffect(cardID uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(cardID)
	if !ok {
		return false
	}
	return c.CommanderForEffect() || slices.ContainsFunc(c.SplitSiblings, func(r ObjectRef) bool {
		o, ok := g.LookupCardForEffect(r.ID)
		return ok && o.CommanderForEffect()
	})
}
