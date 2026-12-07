package game

import "testing"

// S82 gap8 g003: "draw a card from the bottom of your library" is one draw.
func TestDrawFromBottomForEffectTakesTheBottomCardOnce(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	mine := searchLibraryOf(me, "bottom", "second", "middle", "top")
	theirs := searchLibraryOf(opp, "bottom", "middle", "top")
	g.WithWriteLock(func() {
		if err := g.DrawFromBottomForEffect(me.ID, me.ID); err != nil {
			t.Fatal(err)
		}
		if err := g.DrawNForEffect(opp.ID, 1); err != nil {
			t.Fatal(err)
		}
		if err := g.DrawNForEffect(me.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	if !me.Hand.Contains(mine[0]) {
		t.Error("the bottom card was not drawn")
	}
	if !me.Hand.Contains(mine[3]) || me.Hand.Contains(mine[1]) {
		t.Error("the next draw was not the top card")
	}
	if !opp.Hand.Contains(theirs[2]) || opp.Hand.Contains(theirs[0]) {
		t.Error("another player's draw was not from the top")
	}
	for _, e := range g.ScopedEffects {
		for _, m := range e.Mods {
			if m.Kind == ModDrawNextFromBottom {
				t.Error("the record outlived its draw")
			}
		}
	}
}
