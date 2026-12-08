package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S9-21 (#6479): Quest Compleated Beast.

const seam921QuestBeast = "3af5fc37-4ffa-446d-9239-9c2ea8bd7ec9"

func seam921Poison(g *game.Game, p *game.Player) int {
	var n int
	g.ReadSnapshot(func() { n = p.Counters[game.CounterPoison] })
	return n
}

func TestSeam921QuestCompleatedBeastOpponentsCantRemovePoisonOrGainLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Quest Compleated Beast", "Legendary Creature — Phyrexian Beast", seam921QuestBeast, 4, 4)
	g.WithWriteLock(func() {
		for _, p := range []*game.Player{me, opp} {
			if err := g.AddPlayerCounterByForEffect(p.ID, p.ID, game.CounterPoison, 3); err != nil {
				t.Fatalf("give poison: %v", err)
			}
		}
		for _, p := range []*game.Player{me, opp} {
			_ = g.AddPlayerCounterByForEffect(p.ID, p.ID, game.CounterPoison, -2)
		}
	})
	if n := seam921Poison(g, opp); n != 3 {
		t.Errorf("an opponent removed poison counters: %d left, want 3", n)
	}
	if n := seam921Poison(g, me); n != 1 {
		t.Errorf("my own poison removal: %d left, want 1", n)
	}
	life := opp.Life
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(opp.ID, opp.ID, 5) })
	if opp.Life != life {
		t.Errorf("an opponent gained life: %d, want %d", opp.Life, life)
	}
}

func TestSeam921QuestCompleatedBeastCantBeBlockedByTokens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := effectstest.B12Push(g, me.ID, "Quest Compleated Beast", "Legendary Creature — Phyrexian Beast", seam921QuestBeast, 4, 4)
	tok := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Soldier", TypeLine: "Token Creature — Soldier",
		Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other Bear", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, beast)
	// Menace needs two blockers; a token and a nontoken creature together
	// are still refused, two nontoken creatures are not.
	if err := g.Clone().DeclareBlockers([]game.BlockDeclaration{{Blocker: tok, Attacker: beast}, {Blocker: bear, Attacker: beast}}); err == nil {
		t.Error("a token blocked the Beast")
	}
	if err := g.Clone().DeclareBlockers([]game.BlockDeclaration{{Blocker: other, Attacker: beast}, {Blocker: bear, Attacker: beast}}); err != nil {
		t.Errorf("two nontoken creatures blocking: %v", err)
	}
}

func TestSeam921QuestCompleatedBeastHitsTheBattleThatPlayerProtects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	beast := effectstest.B12Push(g, me.ID, "Quest Compleated Beast", "Legendary Creature — Phyrexian Beast", seam921QuestBeast, 4, 4)
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Opp's Siege", TypeLine: "Battle — Siege",
		Owner: me.ID, Controller: me.ID, ProtectorPlayerID: opp.ID, Counters: map[string]int{game.CounterDefense: 7}})
	elsewhere := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Third's Siege", TypeLine: "Battle — Siege",
		Owner: me.ID, Controller: me.ID, ProtectorPlayerID: third.ID, Counters: map[string]int{game.CounterDefense: 7}})
	myLife, oppLife := me.Life, opp.Life
	effectstest.BrAttack(t, g, beast)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B04WaitForPick(t, g, me.ID)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if effectstest.HasID(p.PickTargetCards, elsewhere) || !effectstest.HasID(p.PickTargetCards, mine) {
		t.Errorf("offered %v: only the battle the damaged player protects may be picked", p.PickTargetCards)
	}
	effectstest.PickCard(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	var defense int
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == mine {
				defense = c.Counters[game.CounterDefense]
			}
		}
	})
	if defense != 3 {
		t.Errorf("the battle has %d defense counters, want 3 (4 damage)", defense)
	}
	if opp.Life != oppLife-4 {
		t.Errorf("the opponent is at %d, want %d", opp.Life, oppLife-4)
	}
	if n := seam921Poison(g, opp); n != 2 {
		t.Errorf("the opponent has %d poison counters, want 2 (toxic 2)", n)
	}
	if me.Life != myLife+8 {
		t.Errorf("I am at %d, want %d (lifelink on both)", me.Life, myLife+8)
	}
}

func TestSeam921QuestCompleatedBeastIsRegistered(t *testing.T) {
	spec, ok := effects.Lookup(seam921QuestBeast)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.OpponentsCantRemovePoisonCounters {
		t.Fatalf("Quest Compleated Beast: %+v", spec)
	}
}
