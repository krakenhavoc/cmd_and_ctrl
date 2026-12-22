package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// #7243: a keyword given until end of turn is named, and only that one.
func TestTemporaryKeywordsAreTheOnesThatEndThisTurn(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := NewCard("Bear", me.ID)
	bear.TypeLine = "Creature — Bear"
	bear.Keywords = []string{"flying"}
	other := NewCard("Other", me.ID)
	other.TypeLine = "Creature — Bear"
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(bear)
		g.Battlefield.PushTop(other)
		give := func(d Duration, kws ...string) {
			g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(bear.InstanceID),
				[]Mod{AddKeywordsMod(kws...)}, d, "test grant")
		}
		give(g.UntilEndOfTurnDuration(), "indestructible", "flying", "haste")
		give(g.UntilYourNextTurnDuration(me.ID), "haste")
		give(g.UntilEndOfYourNextTurnDuration(me.ID), "trample")
	})
	read := func(id uuid.UUID) (out []string) {
		scopedEffectChar(t, g, id) // runs the layer pass
		g.WithWriteLock(func() {
			c, ok := g.LookupCardPtrForEffect(id)
			if !ok {
				t.Fatal("card missing")
			}
			out = g.TemporaryKeywordsForEffect(c)
		})
		return out
	}
	// Flying is printed, haste also lasts to the next turn, and trample
	// ends with a later turn.
	if got := read(bear.InstanceID); !slices.Equal(got, []string{"indestructible"}) {
		t.Errorf("temporary keywords = %v, want [indestructible]", got)
	}
	if got := read(other.InstanceID); got != nil {
		t.Errorf("a creature nothing affects has temporary keywords %v", got)
	}
}
