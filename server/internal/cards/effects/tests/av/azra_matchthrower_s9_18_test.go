package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// azra_matchthrower_s9_18_test.go — battlebond (GAP9 seam S9-18, batch
// h030, #6479).

const s918Azra = "ccdbb801-adbd-4248-8b1f-d509fdf52404"

func TestS918AzraIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(s918Azra)
	if !ok || spec.Name != "Azra Matchthrower" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Azra Matchthrower: %v %+v", ok, spec.Completeness)
	}
}

func s918EnterFromHand(t *testing.T, g *game.Game, owner *game.Player, c game.Card) uuid.UUID {
	t.Helper()
	if c.InstanceID == uuid.Nil {
		c.InstanceID = uuid.New()
	}
	c.Owner, c.Controller = owner.ID, owner.ID
	owner.Hand.PushTop(c)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: owner.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, c.InstanceID); err != nil {
		t.Fatalf("move %s to battlefield: %v", c.Name, err)
	}
	return c.InstanceID
}

func s918Point(t *testing.T, g *game.Game, owner *game.Player) uuid.UUID {
	return s918EnterFromHand(t, g, owner, game.Card{Name: "Point", TypeLine: "Battle — Control Point", StartingDefense: 5})
}

func s918AzraCard() game.Card {
	return game.Card{Name: "Azra Matchthrower", OracleID: s918Azra, TypeLine: "Creature — Azra Warrior", Power: 4, Toughness: 4}
}

// s918AnswerPair resolves the battlebond trigger and answers its question
// with `pick` (nil declines).
func s918AnswerPair(t *testing.T, g *game.Game, chooser uuid.UUID, pick []uuid.UUID) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == chooser {
			if err := g.ResolveOwnPermanents(c.ID, chooser, pick); err != nil {
				t.Fatalf("answer the battlebond question: %v", err)
			}
			return
		}
	}
	t.Fatal("no battlebond question was asked")
}

func s918Partner(g *game.Game, id uuid.UUID) uuid.UUID {
	var out uuid.UUID
	g.WithWriteLock(func() { out = g.PairedWithForEffect(id) })
	return out
}

func TestS918AzraPairsWithABattleOnEitherEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	battle := s918Point(t, g, me)
	azra := s918EnterFromHand(t, g, me, s918AzraCard())
	s918AnswerPair(t, g, me.ID, []uuid.UUID{battle})
	if s918Partner(g, azra) != battle || s918Partner(g, battle) != azra {
		t.Fatal("Azra entering did not pair it with the battle")
	}
	// Both have the granted trigger.
	for _, id := range []uuid.UUID{azra, battle} {
		if n := effectstest.GrantedTriggerCount(g, id); n == 0 {
			t.Errorf("%v has no granted trigger while paired", id)
		}
	}

	// A second Azra and a battle entering later.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	azra2 := s918EnterFromHand(t, g2, me2, s918AzraCard())
	effectstest.PassPriorityAroundTable(t, g2)
	battle2 := s918Point(t, g2, me2)
	s918AnswerPair(t, g2, me2.ID, []uuid.UUID{battle2})
	if s918Partner(g2, azra2) != battle2 {
		t.Fatal("a battle entering did not pair with Azra")
	}
}

func TestS918AzraPairedBattleDealtCombatDamagePingsAndThePairEndsWithControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	battle := s918Point(t, g, me)
	azra := s918EnterFromHand(t, g, me, s918AzraCard())
	s918AnswerPair(t, g, me.ID, []uuid.UUID{battle})
	if s918Partner(g, azra) != battle {
		t.Fatal("not paired")
	}
	a1 := effectstest.PushCreatureToBattlefieldForTest(g, active.ID, "Raider One")
	a2 := effectstest.PushCreatureToBattlefieldForTest(g, active.ID, "Raider Two")
	effectstest.AdvanceToStepInTurn(t, g, game.StepDeclareAttackers)
	for _, a := range []uuid.UUID{a1, a2} {
		if err := g.DeclareAttacker(a, battle); err != nil {
			t.Fatalf("attack the battle: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceToStepInTurn(t, g, game.StepCombatDamage)
	// Two attackers, one batch of combat damage: one trigger, one ping.
	before := active.Life
	for i := 0; i < 4; i++ {
		effectstest.AnswerPickTargetPlayerIfOpen(t, g, active.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	pings := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventDealDamage && ev.Source == battle && ev.Target == active.ID {
			pings++
		}
	}
	if pings != 1 || active.Life != before-1 {
		t.Errorf("%d pings from the battle, life %d (was %d); want one ping of 1", pings, active.Life, before)
	}

	// Another player gains control of the battle: the pair ends.
	g.WithWriteLock(func() {
		_ = g.GainControlForEffect(azra, battle, active.ID, game.Duration{}, "test steal")
	})
	if s918Partner(g, azra) != uuid.Nil {
		t.Error("the pair outlived a change of control")
	}
}

// TestS918AzraDeclinedLeavesTheBattleWithoutTheTrigger — the pairing is a
// "may": declined, neither permanent has the granted ability.
func TestS918AzraDeclinedLeavesTheBattleWithoutTheTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	battle := s918Point(t, g, me)
	azra := s918EnterFromHand(t, g, me, s918AzraCard())
	s918AnswerPair(t, g, me.ID, nil)
	if s918Partner(g, azra) != uuid.Nil {
		t.Fatal("a declined battlebond paired anyway")
	}
	for _, id := range []uuid.UUID{azra, battle} {
		if n := effectstest.GrantedTriggerCount(g, id); n != 0 {
			t.Errorf("%v has %d granted triggers while unpaired", id, n)
		}
	}
}
