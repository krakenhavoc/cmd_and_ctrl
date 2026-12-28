package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The rulings on Ashiok, Dream Render, Stranglehold and Leonin Arbiter: a
// spell that says "search your library ... then shuffle" still shuffles when
// the search can't happen, and does the rest of what it says; one that says
// "you may search your library" can't be chosen, so it doesn't shuffle.

const (
	noSearchAshiok    = "93723b12-db34-4047-885e-8606415b1553"
	noSearchStrangle  = "b66c6e3a-daed-43a3-95d6-4f9d6223bbf1"
	noSearchArbiter   = "a33f6070-590c-4be8-9180-b1ac2608cbc4"
	noSearchGrimTutor = "e62f8d69-a559-4f13-a5c9-5fb750b4af2c"
	noSearchPath      = "d683d985-9888-4d21-8b5f-69e69ce4a03b"
)

// noSearchShuffles counts the shuffles of who's library.
func noSearchShuffles(g *game.Game, who uuid.UUID) (n int) {
	for _, ev := range g.Events {
		if ev.Kind == game.EventLibraryShuffled && ev.Target == who {
			n++
		}
	}
	return n
}

func noSearchBlock(g *game.Game, holder uuid.UUID, name string) {
	switch name {
	case "Ashiok, Dream Render":
		effectstest.S82Walker(g, holder, name, noSearchAshiok, 5)
	case "Stranglehold":
		effectstest.PushCatalogPermanent(g, holder, name, "Enchantment", noSearchStrangle, false)
	case "Leonin Arbiter":
		effectstest.PushCatalogPermanent(g, holder, name, "Creature — Cat Cleric", noSearchArbiter, false)
	}
}

func TestAPreventedSearchStillShufflesAndDoesTheRest(t *testing.T) {
	for _, block := range []string{"Ashiok, Dream Render", "Stranglehold", "Leonin Arbiter"} {
		t.Run(block, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
			noSearchBlock(g, opp.ID, block)
			effectstest.SeedSearchLibrary(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
			life, shuffles, from := me.Life, noSearchShuffles(g, me.ID), len(g.Events)

			effectstest.CastCatalogSpell(t, g, "Grim Tutor", "Sorcery", noSearchGrimTutor, nil)
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.SearchChoiceFor(g, me.ID) != nil || me.Library.Size() != 2 {
				t.Fatal("the library was searched")
			}
			if got := noSearchShuffles(g, me.ID) - shuffles; got != 1 {
				t.Errorf("Grim Tutor shuffled %d times, want 1", got)
			}
			if got := life - me.Life; got != 3 {
				t.Errorf("Grim Tutor cost %d life, want 3", got)
			}

			effectstest.CastCatalogSpell(t, g, "Cultivate", "Sorcery", effectstest.C2875CultivateOracle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			if got := noSearchShuffles(g, me.ID) - shuffles; got != 2 {
				t.Errorf("Cultivate shuffled %d times, want 1", got-1)
			}
			if n, _ := effectstest.SearchEventsSince(g, from); n != 0 {
				t.Errorf("%d searches were announced", n)
			}
		})
	}
}

func TestAPreventedMaySearchDoesNotShuffle(t *testing.T) {
	for _, block := range []string{"Stranglehold", "Leonin Arbiter"} {
		t.Run(block, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, victim := g.Seats[g.Turn.ActiveSeat], effectstest.Top100Opponent(g)
			noSearchBlock(g, me.ID, block)
			bear := effectstest.SeedPermanentFor(g, victim.ID, "Grizzly Bears", "Creature — Bear")
			effectstest.StapleLibraryCard(victim, "Forest", "Basic Land — Forest")
			shuffles := noSearchShuffles(g, victim.ID)
			effectstest.CastCatalogSpell(t, g, "Path to Exile", "Instant", noSearchPath, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
			effectstest.PassPriorityAroundTable(t, g)
			if !g.Exile.Contains(bear) || effectstest.SearchChoiceFor(g, victim.ID) != nil {
				t.Fatal("the creature was not exiled, or its controller was offered the search")
			}
			if got := noSearchShuffles(g, victim.ID) - shuffles; got != 0 {
				t.Errorf("the library was shuffled %d times by a search its owner can't choose to make", got)
			}
		})
	}
}

// An and/or search can still look in the graveyard, and only there.
func TestAPreventedLibrarySearchLeavesTheGraveyardHalf(t *testing.T) {
	for _, block := range []string{"Ashiok, Dream Render", "Stranglehold", "Leonin Arbiter"} {
		t.Run(block, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
			noSearchBlock(g, opp.ID, block)
			effectstest.SeedSearchLibrary(me, game.Card{Name: "Library Bear", TypeLine: "Creature — Bear"})
			bear := effectstest.B17GraveyardCard(me, "Grave Bear", "Creature — Bear", "{1}{G}")
			shuffles := noSearchShuffles(g, me.ID)
			effectstest.CastXSpell(t, g, "Finale of Devastation", "Sorcery", effectstest.LgFinaleOracle, "{X}{G}{G}", 3, nil)
			effectstest.PassPriorityAroundTable(t, g)
			c := effectstest.SearchChoiceFor(g, me.ID)
			if c == nil {
				t.Fatal("the graveyard half was not offered")
			}
			if c.SearchZonesPending() {
				t.Error("the library is still on offer as a zone to search")
			}
			effectstest.AnswerSearchByID(t, g, me.ID, bear)
			if !g.Battlefield.Contains(bear) {
				t.Error("the creature in the graveyard was not put onto the battlefield")
			}
			if got := noSearchShuffles(g, me.ID) - shuffles; got != 0 {
				t.Errorf("the library was shuffled %d times though it was not searched", got)
			}
		})
	}
}
