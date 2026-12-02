package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// champion_of_the_hareish_test.go — #5465: buddy list and the
// another-creature-enters trigger.

const oracleChampionOfTheHareish = "91213e68-5a02-4a53-afd5-d317b02c5c93"

func championList(g *game.Game, p uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() { out = g.BuddyListForEffect(p) })
	return out
}

func championCounters(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.FindCardAnywhere(t, g, id).Counters["+1/+1"]
}

// championEnter puts a creature onto the battlefield under `owner` and
// resolves whatever it set off.
func championEnter(t *testing.T, g *game.Game, owner uuid.UUID, name, typeLine string) uuid.UUID {
	t.Helper()
	id := effectstest.EnterFromHand(t, g, owner, name, typeLine, "")
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// TestChampionOfTheHareishBuddyList walks the card: it writes one of its
// own types as it enters (the controller picks Rabbit over Soldier); a
// Rabbit entering later gets it a counter; an Elf Druid has no type on the
// list, so one of its types is written (Druid, picked) and no counter; a
// lone-typed Human is written without a question; then a Druid earns a
// counter.
func TestChampionOfTheHareishBuddyList(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	champ := effectstest.EnterFromHand(t, g, me.ID, "Champion of the Hareish", "Creature — Rabbit Soldier", oracleChampionOfTheHareish)
	effectstest.BlbSTPickOption(t, g, me.ID, "Rabbit")
	if got := championList(g, me.ID); len(got) != 1 || got[0] != "Rabbit" {
		t.Fatalf("buddy list %v after entering, want [Rabbit]", got)
	}

	championEnter(t, g, me.ID, "Hare Apparent", "Creature — Rabbit Noble")
	if n := championCounters(t, g, champ); n != 1 {
		t.Fatalf("a Rabbit entered and the Champion has %d counters, want 1", n)
	}

	championEnter(t, g, me.ID, "Llanowar Elves", "Creature — Elf Druid")
	effectstest.BlbSTPickOption(t, g, me.ID, "Druid")
	if n := championCounters(t, g, champ); n != 1 {
		t.Fatalf("an Elf Druid entered and the Champion has %d counters, want still 1", n)
	}
	championEnter(t, g, me.ID, "Villager", "Creature — Human")
	if got := championList(g, me.ID); len(got) != 3 || got[1] != "Druid" || got[2] != "Human" {
		t.Fatalf("buddy list %v, want [Rabbit Druid Human]", got)
	}
	championEnter(t, g, me.ID, "Fyndhorn Elves", "Creature — Elf Druid")
	if n := championCounters(t, g, champ); n != 2 {
		t.Fatalf("a Druid entered and the Champion has %d counters, want 2", n)
	}
	if got := championList(g, me.ID); len(got) != 3 {
		t.Fatalf("a counter was earned and the list changed: %v", got)
	}
}

// TestChampionOfTheHareishReadsOnlyYourCreaturesAndYourList — another
// player's creature does not trigger it, and an opponent's list is theirs.
func TestChampionOfTheHareishReadsOnlyYourCreaturesAndYourList(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	champ := effectstest.EnterFromHand(t, g, me.ID, "Champion of the Hareish", "Creature — Rabbit Soldier", oracleChampionOfTheHareish)
	effectstest.BlbSTPickOption(t, g, me.ID, "Soldier")
	championEnter(t, g, opp.ID, "Their Soldier", "Creature — Human Soldier")
	if n := championCounters(t, g, champ); n != 0 {
		t.Fatalf("an opponent's Soldier gave the Champion %d counters", n)
	}
	if got := championList(g, opp.ID); len(got) != 0 {
		t.Fatalf("the opponent has a buddy list %v", got)
	}
}

// TestChampionOfTheHareishWritesNothingWhenItsTypesAreListed — a second
// Champion entering with Rabbit and Soldier both listed writes nothing and
// asks nothing.
func TestChampionOfTheHareishWritesNothingWhenItsTypesAreListed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		g.WriteOnBuddyListForEffect(me.ID, uuid.Nil, "Rabbit")
		g.WriteOnBuddyListForEffect(me.ID, uuid.Nil, "Soldier")
	})
	effectstest.EnterFromHand(t, g, me.ID, "Champion of the Hareish", "Creature — Rabbit Soldier", oracleChampionOfTheHareish)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("asked to write with both types already listed")
	}
	if got := championList(g, me.ID); len(got) != 2 {
		t.Fatalf("buddy list %v", got)
	}
}
