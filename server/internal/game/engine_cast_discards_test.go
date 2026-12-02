package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// engine_cast_discards_test.go — the S82 seam discard-cost-forms
// (#5458): a cast's random and whole-hand discards, named by the engine
// (CR 701.9b; CR 601.2h pays the random cost after the others).

func ecdHand(g *Game, p *Player, n int) []uuid.UUID {
	p.Hand.Cards = nil
	var out []uuid.UUID
	for i := 0; i < n; i++ {
		c := NewCard("Hand Card", p.ID)
		p.Hand.PushTop(c)
		out = append(out, c.InstanceID)
	}
	return out
}

func TestEngineCastDiscardsDrawAtRandomFromTheRestOfTheHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := ecdHand(g, me, 3)
	cast, taken := ids[0], ids[1]
	plan := []costPayment{{cost: AdditionalCost{DiscardCards: 1, DiscardAtRandom: true}}}
	var got []uuid.UUID
	var err error
	g.WithWriteLock(func() { got, err = g.engineCastDiscardsLocked(me.ID, cast, plan, 0, []uuid.UUID{taken}, nil) })
	if err != nil || len(got) != 1 || got[0] != ids[2] {
		t.Fatalf("drew %v (%v), want the one card neither cast nor taken", got, err)
	}
	// A re-run reuses its draw; a preset outside the pool is refused.
	g.WithWriteLock(func() {
		got, err = g.engineCastDiscardsLocked(me.ID, cast, plan, 0, []uuid.UUID{taken}, []uuid.UUID{ids[2]})
	})
	if err != nil || len(got) != 1 || got[0] != ids[2] {
		t.Errorf("preset re-run gave %v (%v)", got, err)
	}
	g.WithWriteLock(func() {
		_, err = g.engineCastDiscardsLocked(me.ID, cast, plan, 0, []uuid.UUID{taken}, []uuid.UUID{taken})
	})
	if err == nil {
		t.Error("a preset naming a taken card was accepted")
	}
}

// CR 118.3: a random discard with no card to draw can't be paid.
func TestEngineCastDiscardsRefuseAShortHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := ecdHand(g, me, 1)
	plan := []costPayment{{cost: AdditionalCost{DiscardCards: 1, DiscardAtRandom: true}}}
	var err error
	g.WithWriteLock(func() { _, err = g.engineCastDiscardsLocked(me.ID, ids[0], plan, 0, nil, nil) })
	if !errors.Is(err, ErrCantPayRandomDiscard) {
		t.Fatalf("err = %v, want ErrCantPayRandomDiscard", err)
	}
}

// "Discard your hand" names every other card; an empty rest pays it.
func TestEngineCastDiscardsTakeTheWholeHand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := ecdHand(g, me, 3)
	plan := []costPayment{{cost: AdditionalCost{DiscardHand: true}}}
	var got []uuid.UUID
	var err error
	g.WithWriteLock(func() { got, err = g.engineCastDiscardsLocked(me.ID, ids[0], plan, 0, nil, nil) })
	if err != nil || len(got) != 2 {
		t.Fatalf("named %v (%v), want the two other cards", got, err)
	}
	if (&AdditionalCost{DiscardHand: true}).DiscardCount(0) != 0 || (&AdditionalCost{DiscardCards: 1, DiscardAtRandom: true}).DiscardCount(0) != 0 {
		t.Error("the caster is asked to name cards the engine names")
	}
}

// The draw rides a parked cast as data (AssistAnnounce.EngineDiscards).
func TestEngineDiscardsRideAParkedCast(t *testing.T) {
	id := uuid.New()
	a := newAssistAnnounce(CastSpellParams{engineDiscards: []uuid.UUID{id}})
	if len(a.Params.engineDiscards) != 0 || len(a.EngineDiscards) != 1 {
		t.Fatal("the draw was not written as data")
	}
	if p := a.params(); len(p.engineDiscards) != 1 || p.engineDiscards[0] != id {
		t.Fatalf("restored %v", p.engineDiscards)
	}
}
