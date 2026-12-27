package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// last_attached_host.go — "enchanted creature", "equipped creature" and
// "enchanted permanent" in an attachment's own ability, as that ability
// resolves (#8893).
//
// CR 608.2h: an effect that needs information about its source uses the
// source as it is now, or as it last existed once it has left the
// battlefield. An Aura destroyed with its upkeep trigger on the stack still
// has an "enchanted creature": the one it was attached to as it left. That
// is Forced Adaptation's printed ruling, and Quiet Disrepair's, Followed
// Footsteps's and Mechanized Production's.
//
// Both ends of the link are read as OBJECTS (CR 400.7):
//
//   - The attachment is the object the ability came from
//     (Context.SourceRef). An Aura that left and came back attached to
//     something else is a new object, and its new host is not the answer.
//   - The host is the object the link was made to
//     (PermanentInfo.AttachedObject). A creature that was blinked is not the
//     enchanted creature any more, and an attachment whose host had already
//     gone when it left enchanted nothing.
//
// AttachedHostFor stays for a clause that asks about the present: "if this
// permanent is attached to a creature you control" (Springheart Nantuko), or
// a condition on an attachment the effect is about to act on.

// LastAttachedObject names the permanent `item`'s source is attached to, or
// was attached to as it last existed on the battlefield. False when it was
// attached to nothing. The host itself may have left since: that is
// LastAttachedHost's question.
//
// Caller must hold g.mu in write mode.
func LastAttachedObject(g *game.Game, item *game.StackItem) (game.ObjectRef, bool) {
	src, ok := g.SourceObjectForEffect(item)
	if !ok {
		return game.ObjectRef{}, false
	}
	return lastAttachedObjectOf(g, src)
}

// lastAttachedObjectOf is LastAttachedObject for any attachment.
func lastAttachedObjectOf(g *game.Game, src game.ObjectRef) (game.ObjectRef, bool) {
	info, ok := g.PermanentForEffect(src)
	if !ok {
		return game.ObjectRef{}, false
	}
	if info.Left {
		if info.AttachedObject == nil {
			return game.ObjectRef{}, false
		}
		return *info.AttachedObject, true
	}
	host := AttachedHostFor(g, src.ID)
	if host == nil {
		return game.ObjectRef{}, false
	}
	return game.ObjectRef(game.ObjectRefOf(*host)), true
}

// LastAttachedHost is LastAttachedObject while that permanent is still the
// same object on the battlefield, for an effect that does something to it.
// Nil when there is nothing to act on. The card is a copy.
//
// Caller must hold g.mu in write mode.
func LastAttachedHost(g *game.Game, item *game.StackItem) *game.Card {
	ref, ok := LastAttachedObject(g, item)
	if !ok {
		return nil
	}
	return liveObject(g, ref)
}

// LastAttachedHostID is LastAttachedHost's ID, or uuid.Nil when there is
// nothing to act on.
//
// Caller must hold g.mu in write mode.
func LastAttachedHostID(g *game.Game, item *game.StackItem) uuid.UUID {
	if host := LastAttachedHost(g, item); host != nil {
		return host.InstanceID
	}
	return uuid.Nil
}

// liveObject is a copy of the named permanent while it is still the same
// object on the battlefield, and nil once it is not.
func liveObject(g *game.Game, ref game.ObjectRef) *game.Card {
	if !OnBattlefield(g, ref.ID) {
		return nil
	}
	host, ok := g.LookupCardForEffect(ref.ID)
	if !ok || host.ObjectEpoch != ref.Epoch {
		return nil
	}
	return &host
}

// LastAttachedHostController is "enchanted creature's controller": who
// controls the host now, or who controlled it as it last existed.
//
// Caller must hold g.mu in write mode.
func LastAttachedHostController(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	ref, ok := LastAttachedObject(g, item)
	if !ok {
		return uuid.Nil, false
	}
	info, ok := g.PermanentForEffect(ref)
	if !ok {
		return uuid.Nil, false
	}
	return info.Controller, true
}

// LastAttachedHostTokenTemplate is the template for "a token that's a copy
// of enchanted creature". A host that left at the same time as the
// attachment is copied as it last existed (Followed Footsteps's and
// Mechanized Production's rulings), even if its card is back on the
// battlefield as a new object.
//
// Caller must hold g.mu in write mode.
func LastAttachedHostTokenTemplate(g *game.Game, item *game.StackItem) (game.Card, bool) {
	ref, ok := LastAttachedObject(g, item)
	if !ok {
		return game.Card{}, false
	}
	// TokenCopyTemplate goes by card, so it is the read only while the card
	// is that permanent or has not moved since it left.
	if e := g.ObjectEpochForEffect(ref.ID); e == ref.Epoch || e == ref.Epoch+1 && !OnBattlefield(g, ref.ID) {
		if tmpl, ok := TokenCopyTemplate(g, ref.ID); ok {
			return tmpl, true
		}
	}
	return g.TokenCopyTemplateForObjectForEffect(ref)
}
