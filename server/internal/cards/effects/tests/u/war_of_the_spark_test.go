package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const warOfTheSparkOracle = "9bb259d0-09f6-4564-8cd1-73b4d0e5b4fc"

func warCard(p *game.Player, name, typeLine, set string) game.Card {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Power: 2, Toughness: 2,
		Owner: p.ID, Controller: p.ID}
	if set != "" {
		c.Printed = &game.PrintedFacts{SetCode: set, SetName: set}
	}
	return c
}

func warSettleUntil(t *testing.T, g *game.Game, done func() bool) {
	t.Helper()
	for i := 0; i < 12 && !done(); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !done() {
		t.Fatalf("the expected prompt never opened: %+v", g.PendingChoices)
	}
}

// The whole Saga. I: each player may put a planeswalker or Zombie card
// from War of the Spark (its printing) from hand or graveyard — not a
// Zombie from another set, not a card with no printing. II: sacrifice any
// number of creatures and/or planeswalkers; each opponent sacrifices that
// many. III: exile up to one target Bolas (a planeswalker type), then
// proliferate three times.
func TestWarOfTheSparkPutsWarCardsEdictsAndExilesABolas(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)

	warWalker := warCard(me, "Spark Walker", "Legendary Planeswalker — Bolas", "war")
	oldZombie := warCard(me, "Old Zombie", "Creature — Zombie", "m21")
	bareZombie := warCard(me, "Bare Zombie", "Creature — Zombie", "")
	graveZombie := warCard(me, "Grave Zombie", "Creature — Zombie", "war")
	theirZombie := warCard(opp, "Their Zombie", "Creature — Zombie", "war")
	me.Hand.PushTop(warWalker)
	me.Hand.PushTop(oldZombie)
	me.Hand.PushTop(bareZombie)
	me.Graveyard.PushTop(graveZombie)
	opp.Hand.PushTop(theirZombie)
	theirBear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)

	saga := effectstest.CastCatalogSpell(t, g, "War of the Spark", "Enchantment — Saga", warOfTheSparkOracle, nil)

	// Chapter I.
	warSettleUntil(t, g, func() bool { return effectstest.LatestChooseCardsFor(g, me.ID) != nil })
	mine := effectstest.LatestChooseCardsFor(g, me.ID)
	if !effectstest.HasID(mine.ChooseCards, warWalker.InstanceID) || !effectstest.HasID(mine.ChooseCards, graveZombie.InstanceID) {
		t.Errorf("chapter I offers %v; want the War of the Spark planeswalker in hand and Zombie in the graveyard", mine.ChooseCards)
	}
	if effectstest.HasID(mine.ChooseCards, oldZombie.InstanceID) || effectstest.HasID(mine.ChooseCards, bareZombie.InstanceID) {
		t.Error("chapter I offered a Zombie that is not from War of the Spark")
	}
	if mine.ChooseMin != 0 || mine.ChooseMax != 1 {
		t.Errorf("bounds %d..%d, want \"may put a card\": 0..1", mine.ChooseMin, mine.ChooseMax)
	}
	if err := g.ResolveChooseCards(mine.ID, me.ID, []uuid.UUID{graveZombie.InstanceID}); err != nil {
		t.Fatalf("my pick: %v", err)
	}
	theirs := effectstest.LatestChooseCardsFor(g, opp.ID)
	if theirs == nil {
		t.Fatal("the opponent with a War of the Spark Zombie in hand is asked")
	}
	if err := g.ResolveChooseCards(theirs.ID, opp.ID, []uuid.UUID{theirZombie.InstanceID}); err != nil {
		t.Fatalf("their pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, graveZombie.InstanceID); !ok || c.Controller != me.ID {
		t.Fatal("my War of the Spark Zombie did not come back from my graveyard under my control")
	}
	if c, ok := effectstest.BattlefieldCard(g, theirZombie.InstanceID); !ok || c.Controller != opp.ID {
		t.Fatal("their War of the Spark Zombie did not enter under their control")
	}
	if !me.Hand.Contains(warWalker.InstanceID) {
		t.Error("the planeswalker I did not choose left my hand")
	}

	// Chapter II.
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)
	warSettleUntil(t, g, func() bool {
		return effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) != nil
	})
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if !effectstest.HasID(pick.ChooseCards, graveZombie.InstanceID) || pick.ChooseMin != 0 {
		t.Fatalf("chapter II offers %v from %d; want my creatures, any number", pick.ChooseCards, pick.ChooseMin)
	}
	if err := g.ResolveOwnPermanents(pick.ID, me.ID, []uuid.UUID{graveZombie.InstanceID}); err != nil {
		t.Fatalf("chapter II pick: %v", err)
	}
	warSettleUntil(t, g, func() bool { return effectstest.SacrificeChoiceFor(g, opp.ID) != nil })
	if g.Battlefield.Contains(graveZombie.InstanceID) {
		t.Fatal("my chosen creature was not sacrificed")
	}
	effectstest.AnswerSacrifice(t, g, opp.ID, theirBear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirBear) || !g.Battlefield.Contains(theirZombie.InstanceID) {
		t.Fatal("the opponent should have sacrificed exactly the one creature they chose")
	}

	// Chapter III.
	bolas := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Bolas",
		TypeLine: "Legendary Planeswalker — Bolas", Counters: map[string]int{game.CounterLoyalty: 3},
		Owner: opp.ID, Controller: opp.ID})
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Jace",
		TypeLine: "Legendary Planeswalker — Jace", Counters: map[string]int{game.CounterLoyalty: 3},
		Owner: opp.ID, Controller: opp.ID})
	grower := effectstest.PushCounterCreature(g, me.ID, "My Grower", game.CounterPlusOne, 1)
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)
	warSettleUntil(t, g, func() bool { return effectstest.LatestPickTarget(g, me.ID) != nil })
	target := effectstest.LatestPickTarget(g, me.ID)
	if !effectstest.HasID(target.PickTargetCards, bolas) || effectstest.HasID(target.PickTargetCards, other) {
		t.Fatalf("chapter III offers %v; want the Bolas and not the Jace", target.PickTargetCards)
	}
	effectstest.PickCard(t, g, me.ID, bolas)
	answered := 0
	for i := 0; i < 20 && answered < 3; i++ {
		if effectstest.ProliferatePrompt(g) != nil {
			effectstest.AnswerProliferate(t, g, grower)
			answered++
			continue
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if answered != 3 {
		t.Fatalf("proliferated %d times, want 3", answered)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bolas) || !g.Battlefield.Contains(other) {
		t.Error("chapter III exiles the target Bolas only")
	}
	if got := effectstest.CounterCount(g, grower, game.CounterPlusOne); got != 4 {
		t.Errorf("my creature has %d +1/+1 counters after three proliferates, want 4", got)
	}
	if g.Battlefield.Contains(saga) {
		t.Error("the Saga is sacrificed after chapter III")
	}
}

// Chapter II with nothing sacrificed: no opponent sacrifices anything.
func TestWarOfTheSparkSacrificingNothingMakesNoOpponentSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)
	effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	theirBear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "War of the Spark", "Enchantment — Saga", warOfTheSparkOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)
	warSettleUntil(t, g, func() bool {
		return effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) != nil
	})
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if err := g.ResolveOwnPermanents(pick.ID, me.ID, nil); err != nil {
		t.Fatalf("choosing none: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SacrificeChoiceFor(g, opp.ID) != nil || !g.Battlefield.Contains(theirBear) {
		t.Error("an opponent was made to sacrifice after I sacrificed nothing")
	}
}
