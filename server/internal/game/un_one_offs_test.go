package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// S7-12 (#6479): the engine pieces of the Un rule-bending one-offs —
// BeginInGraveyard (un_one_offs.go), PlayerCounterCost
// (player_counter_cost.go) and the aggressive combat (aggressive.go).

const beginInGraveyardOracle = "00000000-0000-4000-8000-00000000712a"

// beginInGraveyardTable seats two players with a catalog that gives the
// card of beginInGraveyardOracle "begin the game in your graveyard, lose
// `life`"; player 0's deck holds `n` of it.
func beginInGraveyardTable(t *testing.T, life, n int) (*Game, *Player) {
	t.Helper()
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		if key == beginInGraveyardOracle {
			return &CardDef{BeginInGraveyard: &BeginInGraveyard{LoseLife: life}}
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
	g := NewGame()
	for i := range 2 {
		deck := make([]Card, 20)
		for j := range deck {
			deck[j] = NewCard("filler", uuid.Nil)
		}
		if i == 0 {
			for range n {
				deck = append(deck, Card{InstanceID: uuid.New(), Name: "Ogre", TypeLine: "Creature — Ogre", OracleID: beginInGraveyardOracle})
			}
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	return g, g.Seats[0]
}

func TestBeginInGraveyardWaitsForTheDealAndIsPrivate(t *testing.T) {
	g, me := beginInGraveyardTable(t, 2, 1)
	if g.PendingDealSeat == nil || me.Hand.Size() != 0 {
		t.Fatal("the deal did not wait")
	}
	var prompt *PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.PickThen == beginInGraveyardThen.key {
			prompt = c
		}
	}
	if prompt == nil || prompt.Chooser != me.ID || !prompt.private {
		t.Fatalf("prompt %+v: want a private question to the owner", prompt)
	}
	id := prompt.Source
	life := me.Life
	if err := g.ResolveConfirm(prompt.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	if !me.Graveyard.Contains(id) || me.Library.Contains(id) || me.Hand.Contains(id) {
		t.Fatal("the card is not in the graveyard")
	}
	if me.Life != life-2 {
		t.Fatalf("life %d, want %d", me.Life, life-2)
	}
	if g.PendingDealSeat != nil || me.Hand.Size() != OpeningHandSize || !me.BeginInGraveyardAsked {
		t.Fatalf("deal pending %v, hand %d, asked %v", g.PendingDealSeat, me.Hand.Size(), me.BeginInGraveyardAsked)
	}
}

// A declined question is not asked again when the deal comes back.
func TestBeginInGraveyardDeclineIsAskedOnce(t *testing.T) {
	g, me := beginInGraveyardTable(t, 1, 1)
	var prompt *PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.PickThen == beginInGraveyardThen.key {
			prompt = c
		}
	}
	if prompt == nil {
		t.Fatal("not asked")
	}
	if err := g.ResolveConfirm(prompt.ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil || me.Graveyard.Size() != 0 {
		t.Fatal("a declined card moved, or the deal still waits")
	}
	g.WithWriteLock(func() {
		if g.placeBeginInGraveyardLocked() {
			t.Error("asked again")
		}
	})
}

func TestPlayerCounterCostSpendsAndGives(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	spend := &PlayerCounterCost{Counter: "spark", N: -3}
	if err := PlayerCounterShortfall(me, spend); !errors.Is(err, ErrInsufficientPlayerCounters) {
		t.Fatalf("shortfall with none: %v", err)
	}
	if PlayerCounterShortfall(me, &PlayerCounterCost{Counter: "spark", N: 1}) != nil {
		t.Fatal("a giving cost is short")
	}
	g.WithWriteLock(func() {
		if err := g.payPlayerCounterCostLocked(me.ID, &PlayerCounterCost{Counter: "spark", N: 4}, uuid.Nil); err != nil {
			t.Fatal(err)
		}
	})
	if me.Counters["spark"] != 4 {
		t.Fatalf("spark %d after giving 4", me.Counters["spark"])
	}
	g.WithWriteLock(func() {
		if err := g.payPlayerCounterCostLocked(me.ID, spend, uuid.Nil); err != nil {
			t.Fatal(err)
		}
		if err := g.payPlayerCounterCostLocked(me.ID, spend, uuid.Nil); !errors.Is(err, ErrInsufficientPlayerCounters) {
			t.Fatalf("spending 3 of 1: %v", err)
		}
	})
	if me.Counters["spark"] != 1 {
		t.Fatalf("spark %d after spending 3 of 4", me.Counters["spark"])
	}
}

func aggressiveCreature(g *Game, p *Player, kw ...string) uuid.UUID {
	c := NewCard("Test Creature", p.ID)
	c.TypeLine = "Creature — Test"
	c.Power, c.Toughness = 2, 2
	c.Keywords = kw
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

func TestAggressiveAddsOneRestrictedCombatAfterTheFirst(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a1 := aggressiveCreature(g, me, KeywordAggressive)
	aggressiveCreature(g, me, KeywordAggressive) // a second instance adds nothing
	plain := aggressiveCreature(g, me)
	advanceTo(t, g, StepDeclareAttackers)
	first, turn := g.Turn.PhaseID, g.Turn.Seq
	if err := g.DeclareAttacker(plain, opp.ID); err != nil {
		t.Fatalf("the first combat: %v", err)
	}
	combats := map[int]bool{first: true}
	var second int
	for g.Turn.Seq == turn {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
		if PhaseOf(g.Turn.Step) == PhaseCombat {
			combats[g.Turn.PhaseID] = true
		}
		if g.Turn.Step == StepDeclareAttackers && g.Turn.PhaseID != first && second == 0 {
			second = g.Turn.PhaseID
			if err := g.DeclareAttacker(plain, opp.ID); err == nil {
				t.Fatal("a creature without aggressive attacked in the aggressive combat")
			}
			if err := g.DeclareAttacker(a1, opp.ID); err != nil {
				t.Fatalf("an aggressive creature can't attack in its combat: %v", err)
			}
		}
	}
	if second == 0 || len(combats) != 2 {
		t.Fatalf("combat phases %v, want the first and one aggressive combat", combats)
	}
}
