package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// kozilek_compleated_test.go — #5465: {C/P}, the cast trigger (two poison
// counters, then discard down to two) and annihinfect.

const (
	oracleKozilekCompleated = "fd0592e0-021a-450f-b0fb-e4a242dc16bf"
	kozilekCompleatedType   = "Legendary Creature — Phyrexian Eldrazi"
	kozilekCompleatedCost   = "{8}{C/P}{C/P}"
)

// kozilekCompleatedCast puts Kozilek in the active seat's hand and casts
// it strictly from `pool`, paying `life` {C/P} symbols with life.
func kozilekCompleatedCast(t *testing.T, g *game.Game, pool string, life int) (uuid.UUID, error) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Kozilek, Compleated", TypeLine: kozilekCompleatedType,
		ManaCost: kozilekCompleatedCost, Power: 12, Toughness: 12,
		OracleID: oracleKozilekCompleated, Owner: me.ID, Controller: me.ID,
	})
	effectstest.ToMainForCost(t, g)
	effectstest.FloatForTest(g, me, pool)
	return id, g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, PhyrexianLife: life})
}

// kozilekSetHand gives a player exactly n cards in hand.
func kozilekSetHand(g *game.Game, p *game.Player, n int) {
	g.WithWriteLock(func() {
		p.Hand.Cards = nil
		for i := 0; i < n; i++ {
			p.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	})
}

// TestKozilekCompleatedPaysCPWithColorlessOrLife — one {C/P} with {C} and
// one with 2 life; with neither {C} nor life announced the cast is refused.
func TestKozilekCompleatedPaysCPWithColorlessOrLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	if _, err := kozilekCompleatedCast(t, g, "RRRRRRRRR", 0); err == nil {
		t.Fatal("cast with no {C} and no life paid for {C/P}")
	}
	g2 := effectstest.NewCatalogGame(t)
	me := g2.Seats[g2.Turn.ActiveSeat]
	life := me.Life
	if _, err := kozilekCompleatedCast(t, g2, "RRRRRRRRC", 1); err != nil {
		t.Fatalf("cast paying {C} and 2 life: %v", err)
	}
	if me.Life != life-2 {
		t.Fatalf("life %d, want %d (one {C/P} paid with 2 life)", me.Life, life-2)
	}
}

// TestKozilekCompleatedCastTriggerPoisonsThenDiscardsDownToTwo — every
// opponent gets two poison counters; one with five cards discards three
// of their choice, one with two discards nothing.
func TestKozilekCompleatedCastTriggerPoisonsThenDiscardsDownToTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var big, small *game.Player
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		if big == nil {
			big = p
			kozilekSetHand(g, p, 5)
		} else {
			small = p
			kozilekSetHand(g, p, 2)
		}
	}
	if _, err := kozilekCompleatedCast(t, g, "CCCCCCCCCC", 0); err != nil {
		t.Fatalf("cast: %v", err)
	}
	// The cast trigger is above the spell: one round of passes resolves it.
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := 2
		if p.ID == me.ID {
			want = 0
		}
		if got := p.Counters[game.CounterPoison]; got != want {
			t.Errorf("%s has %d poison counters, want %d", p.Name, got, want)
		}
	}
	if n := effectstest.DiscardOwed(g, big.ID); n != 3 {
		t.Fatalf("the five-card opponent owes %d discards, want 3", n)
	}
	if n := effectstest.DiscardOwed(g, small.ID); n != 0 {
		t.Fatalf("the two-card opponent owes %d discards, want 0", n)
	}
	effectstest.AnswerDiscard(t, g, big.ID, big.Hand.Cards[0].InstanceID, big.Hand.Cards[1].InstanceID, big.Hand.Cards[2].InstanceID)
	if big.Hand.Size() != 2 {
		t.Fatalf("the opponent has %d cards after discarding, want 2", big.Hand.Size())
	}
}

// TestKozilekCompleatedAnnihinfectSacrificesPerPoisonCounter — the
// defending player with three poison counters sacrifices three; with none
// they sacrifice nothing.
func TestKozilekCompleatedAnnihinfectSacrificesPerPoisonCounter(t *testing.T) {
	for _, tc := range []struct{ poison, left int }{{3, 2}, {0, 5}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		koz := effectstest.PushCatalogPermanent(g, me.ID, "Kozilek, Compleated", kozilekCompleatedType, oracleKozilekCompleated, false)
		effectstest.PushAnnFodder(g, opp.ID, 5)
		g.WithWriteLock(func() {
			if opp.Counters == nil {
				opp.Counters = map[string]int{}
			}
			opp.Counters[game.CounterPoison] = tc.poison
		})
		effectstest.DeclareAttack(t, g, opp.ID, koz)
		effectstest.AnnSettle(t, g, nil)
		if got := effectstest.AnnCountOn(g, opp.ID); got != tc.left {
			t.Errorf("with %d poison the defender has %d permanents left, want %d", tc.poison, got, tc.left)
		}
	}
}
