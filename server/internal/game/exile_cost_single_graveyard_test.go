package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// exile_cost_single_graveyard_test.go — S82 #5458: "Exile two creature cards
// from a single graveyard" (Night Soil). The clause reads every player's
// graveyard; the cards named must all come from one (CR 601.2h, 602.2b), and
// a graveyard with fewer matches than the count can't pay it (CR 118.3).

func singleGraveyardCost() *ExileCost {
	return &ExileCost{N: 2, Label: "two creature cards", From: ZoneGraveyard, Match: isCreatureCard, SingleGraveyard: true}
}

func TestSingleGraveyardExileCostOffersOnlyGraveyardsThatCanPay(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	mine := pileOf(me, "Creature — Bear")
	theirs := pileOf(opp, "Creature — Bear", "Sorcery", "Creature — Elf")
	others := pileOf(other, "Creature — Wolf", "Creature — Rat")
	cost := singleGraveyardCost()
	g.WithWriteLock(func() {
		got := g.ExileCostOptionsForEffect(me.ID, uuid.Nil, cost)
		want := []uuid.UUID{theirs[0], theirs[2], others[0], others[1]}
		if !slices.Equal(got, want) {
			t.Fatalf("options are %v, want the creature cards of the graveyards holding two (%v)", got, want)
		}
		if slices.Contains(got, mine[0]) {
			t.Error("the activator's lone creature card was offered: one graveyard can't pay with it")
		}
		if !g.ExileCostPayableForEffect(me.ID, uuid.Nil, cost) {
			t.Error("an opponent's graveyard holding two creature cards can't pay")
		}
		groups := g.ExileCostGraveyardGroupsForEffect(me.ID, uuid.Nil, cost)
		if len(groups) != 2 || groups[0].Seat != opp.ID || groups[1].Seat != other.ID {
			t.Errorf("groups %+v, want the two opponents' graveyards in seat order", groups)
		}
	})
}

func TestSingleGraveyardExileCostRefusesASplitOrAWrongCard(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := pileOf(me, "Creature — Bear", "Creature — Elf")
	theirs := pileOf(opp, "Creature — Bear", "Sorcery", "Creature — Elf")
	cost := singleGraveyardCost()
	g.WithWriteLock(func() {
		if _, err := g.validateExileCardsCostLocked(me.ID, uuid.Nil, cost, []uuid.UUID{mine[0], theirs[0]}, nil); err == nil {
			t.Error("two creature cards from two graveyards paid a single-graveyard cost")
		}
		if _, err := g.validateExileCardsCostLocked(me.ID, uuid.Nil, cost, []uuid.UUID{theirs[0], theirs[1]}, nil); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("a sorcery paid a creature-card clause: %v", err)
		}
		if _, err := g.validateExileCardsCostLocked(me.ID, uuid.Nil, cost, []uuid.UUID{theirs[0]}, nil); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("one card paid a two-card clause: %v", err)
		}
		if _, err := g.validateExileCardsCostLocked(me.ID, uuid.Nil, cost, []uuid.UUID{theirs[0], theirs[2]}, nil); err != nil {
			t.Errorf("two creature cards from an opponent's graveyard did not pay: %v", err)
		}
		if _, err := g.validateExileCardsCostLocked(me.ID, uuid.Nil, cost, []uuid.UUID{mine[0], mine[1]}, nil); err != nil {
			t.Errorf("two creature cards from the activator's graveyard did not pay: %v", err)
		}
	})
}

// CR 118.3: one creature card in each of four graveyards is four cards, but
// no single graveyard pays.
func TestSingleGraveyardExileCostUnpayableWhenNoGraveyardHoldsEnough(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	for _, p := range g.Seats {
		pileOf(p, "Creature — Bear", "Instant")
	}
	cost := singleGraveyardCost()
	g.WithWriteLock(func() {
		if g.ExileCostPayableForEffect(g.Seats[0].ID, uuid.Nil, cost) {
			t.Error("payable with one creature card per graveyard")
		}
		if got := g.ExileCostOptionsForEffect(g.Seats[0].ID, uuid.Nil, cost); len(got) != 0 {
			t.Errorf("options %v, want none", got)
		}
	})
}
