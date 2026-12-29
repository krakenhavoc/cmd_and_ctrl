package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// #10072: one TurnEffects, read once for a whole board, answers each
// permanent as the per-card readers did. The effects cover a pinned set
// over many creatures, a pin to an object that has since left (the same
// instance, a stale stamp), a pump, an animation and a lasting grant.
func TestTurnEffectsAnswerEachCardAsTheReadersDo(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	var tokens []Card
	land := NewCard("Field", me.ID)
	land.TypeLine = "Land"
	g.WithWriteLock(func() {
		for i := 0; i < 12; i++ {
			c := NewCard("Soldier", me.ID)
			c.TypeLine = "Creature — Soldier"
			if i%3 == 0 {
				c.Keywords = []string{"vigilance"}
			}
			g.Battlefield.PushTop(c)
			tokens = append(tokens, c)
		}
		g.Battlefield.PushTop(land)
		var ids []uuid.UUID
		for _, c := range tokens {
			ids = append(ids, c.InstanceID)
		}
		eot := g.UntilEndOfTurnDuration()
		all := g.PinnedObjectsLocked(ids...)
		g.RegisterScopedEffectForEffect(uuid.New(), all,
			[]Mod{AddKeywordsMod("vigilance", "trample"), ModifyPTMod(1, 1)}, eot, "anthem")
		g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(ids[:4]...),
			[]Mod{AddKeywordsMod("trample")}, g.UntilYourNextTurnDuration(me.ID), "lasting")
		// A pin whose stamp no longer matches, beside one that does.
		stale := PinObject(ids[5], 987654)
		g.RegisterScopedEffectForEffect(uuid.New(), []AffectedObject{stale, g.PinnedObjectsLocked(ids[6])[0]},
			[]Mod{AddKeywordsMod("flying")}, eot, "pinned")
		g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(land.InstanceID),
			[]Mod{AddTypesMod("Creature"), ModifyPTMod(3, 3)}, eot, "animate")
	})
	scopedEffectChar(t, g, land.InstanceID) // runs the layer pass
	g.WithWriteLock(func() {
		fx := g.TurnEffectsLocked()
		for _, c := range append(slices.Clone(tokens), land) {
			live, ok := g.LookupCardPtrForEffect(c.InstanceID)
			if !ok {
				t.Fatal("card missing")
			}
			if got, want := fx.TemporaryKeywords(live), g.TemporaryKeywordsForEffect(live); !slices.Equal(got, want) {
				t.Errorf("%s keywords: shared %v, per card %v", c.InstanceID, got, want)
			}
			gp, gt := fx.TemporaryPT(live)
			wp, wt := g.TemporaryPTForEffect(live)
			if gp != wp || gt != wt {
				t.Errorf("%s P/T: shared %d/%d, per card %d/%d", c.InstanceID, gp, gt, wp, wt)
			}
			if got, want := fx.CreatureOnlyThisTurn(live), g.CreatureOnlyThisTurnForEffect(live); got != want {
				t.Errorf("%s creature this turn: shared %v, per card %v", c.InstanceID, got, want)
			}
		}
		read := func(i int) []string {
			c, _ := g.LookupCardPtrForEffect(tokens[i].InstanceID)
			return fx.TemporaryKeywords(c)
		}
		// Every third token prints vigilance and the first four keep
		// trample past this turn, so those drop out; the stale pin gives
		// nothing, the live one flying.
		if got := read(0); got != nil {
			t.Errorf("token 0 temporary keywords = %v, want none", got)
		}
		if got := read(1); !slices.Equal(got, []string{"vigilance"}) {
			t.Errorf("token 1 temporary keywords = %v, want [vigilance]", got)
		}
		if got := read(4); !slices.Equal(got, []string{"vigilance", "trample"}) {
			t.Errorf("token 4 temporary keywords = %v, want [vigilance trample]", got)
		}
		if got := read(5); !slices.Equal(got, []string{"vigilance", "trample"}) {
			t.Errorf("token 5 (stale pin) temporary keywords = %v, want [vigilance trample]", got)
		}
		if got := read(6); !slices.Equal(got, []string{"trample", "flying"}) {
			t.Errorf("token 6 temporary keywords = %v, want [trample flying]", got)
		}
		lc, _ := g.LookupCardPtrForEffect(land.InstanceID)
		if !fx.CreatureOnlyThisTurn(lc) {
			t.Error("the animated land is not a creature only this turn")
		}
		if p, tt := fx.TemporaryPT(lc); p != 3 || tt != 3 {
			t.Errorf("the animated land's temporary P/T = %d/%d, want 3/3", p, tt)
		}
	})
}
