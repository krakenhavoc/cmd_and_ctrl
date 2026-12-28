package game

import "github.com/google/uuid"

// CondSourceOnBattlefield is a permission that is a STATIC ABILITY of the
// permanent that exiled the card ("each player may play lands and cast spells
// from among cards they exiled with this artifact", Uba Mask, Shared Fate): it
// applies while that permanent is on the battlefield and at no other time
// (CR 611.3b), whoever controls it. The object is its ObjectID and CR 400.7
// epoch, so one that left and came back, or a second copy, opens nothing.
//
// A condition and not a ForAsLongAs duration: the holder may go on looking at
// a card exiled face down after the permanent has left (CR 406.3), a
// permission with a window of its own ("this turn") keeps it, and a permanent
// that phases out opens its cards again when it phases in. An on-disk key:
// never renamed, never reused.
const CondSourceOnBattlefield PermissionConditionKey = "source_on_battlefield"

func init() {
	RegisterPermissionCondition(CondSourceOnBattlefield, PermissionConditionSpec{
		Holds: func(g *Game, _ uuid.UUID, c *PermissionCondition) bool {
			source, ok := g.battlefieldCardLocked(c.ObjectID)
			return ok && source.ObjectEpoch == c.ObjectEpoch
		},
		Label: func(*PermissionCondition) string {
			return "as long as the permanent that exiled it is on the battlefield"
		},
	})
}
