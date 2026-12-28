package game

import (
	"testing"

	"github.com/google/uuid"
)

// #9463: only the change that ends with this turn is counted.
func TestTemporaryPTIsTheChangeThatEndsThisTurn(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	push := func(name string) uuid.UUID {
		c := NewCard(name, me.ID)
		c.TypeLine, c.Power, c.Toughness = "Creature — Bear", 2, 5
		g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
		return c.InstanceID
	}
	shrunk, switched, other := push("Shrunk"), push("Switched"), push("Other")
	give := func(id uuid.UUID, d Duration, mods ...Mod) {
		g.WithWriteLock(func() {
			g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(id), mods, d, "test change")
		})
	}
	give(shrunk, g.UntilEndOfTurnDuration(), ModifyPTMod(-4, -4))
	give(shrunk, g.UntilEndOfTurnDuration(), ModifyPTMod(1, 0))
	give(shrunk, g.UntilYourNextTurnDuration(me.ID), ModifyPTMod(-1, -1))
	give(switched, g.UntilEndOfTurnDuration(), ModifyPTMod(-4, -4))
	give(switched, g.UntilEndOfTurnDuration(), SwitchPTMod())
	for _, tc := range []struct {
		name         string
		id           uuid.UUID
		power, tough int
	}{{"shrunk", shrunk, -3, -4}, {"switched", switched, 0, 0}, {"unaffected", other, 0, 0}} {
		g.WithWriteLock(func() {
			c, ok := g.LookupCardPtrForEffect(tc.id)
			if !ok {
				t.Fatalf("%s: card missing", tc.name)
			}
			if p, tough := g.TemporaryPTForEffect(c); p != tc.power || tough != tc.tough {
				t.Errorf("%s: temporary P/T %+d/%+d, want %+d/%+d", tc.name, p, tough, tc.power, tc.tough)
			}
		})
	}
}
