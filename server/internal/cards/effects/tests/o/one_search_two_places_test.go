package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Search your library for up to two basic land cards ... put one onto the
// battlefield tapped and the other into your hand" is ONE search (CR
// 701.23h), though the engine asks for each place in turn.

const (
	oneSearchMindcensor = "d9517c5d-66d0-4178-96fb-a8c04f311ad8"
	oneSearchViewpoint  = "2e338e09-5758-4cc2-9143-21f050a28677"
	oneSearchParting    = "a5852994-d816-4e62-8a03-254223714544"
)

func oneSearchBasic(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Basic Land — " + name}
}

// oneSearchCast casts the sorcery with `lib` as the library, top first,
// and returns the library's IDs with the first prompt open.
func oneSearchCast(t *testing.T, g *game.Game, name, oracle string, lib ...game.Card) []uuid.UUID {
	t.Helper()
	ids := effectstest.SeedSearchLibrary(g.Seats[g.Turn.ActiveSeat], lib...)
	effectstest.CastCatalogSpell(t, g, name, "Sorcery", oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return ids
}

func TestTwoFindsOfOneSearchTriggerArchivistOfOghmaOnce(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Cultivate", effectstest.C2875CultivateOracle},
		{"Kodama's Reach", effectstest.C2875KodamaOracle},
		{"Final Parting", oneSearchParting},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
			effectstest.PushCatalogPermanent(g, opp.ID, "Archivist of Oghma", "Creature — Halfling Cleric", effectstest.ArchivistOfOghmaOracle, false)
			life, from := opp.Life, len(g.Events)
			ids := oneSearchCast(t, g, tc.name, tc.oracle, oneSearchBasic("Forest"), oneSearchBasic("Island"), oneSearchBasic("Swamp"))
			effectstest.AnswerSearchByID(t, g, me.ID, ids[0])
			effectstest.AnswerSearchByID(t, g, me.ID, ids[1])
			effectstest.PassPriorityAroundTable(t, g)
			if got := opp.Life - life; got != 1 {
				t.Errorf("Archivist of Oghma gained %d life from one search, want 1", got)
			}
			if n, shuffled := effectstest.SearchEventsSince(g, from); n != 1 || !shuffled {
				t.Errorf("%d searches announced (shuffled %v), want 1 with its shuffle", n, shuffled)
			}
		})
	}
}

// Ruling: "If you choose to find only one basic land card, you put it onto
// the battlefield tapped." Finding none in the first step ends the search.
func TestCultivateCannotPutItsOnlyLandIntoHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	from := len(g.Events)
	oneSearchCast(t, g, "Cultivate", effectstest.C2875CultivateOracle, oneSearchBasic("Forest"), oneSearchBasic("Island"))
	effectstest.AnswerSearchFailToFind(t, g, me.ID)
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Fatal("a land is offered for the hand although none was put onto the battlefield")
	}
	if n, shuffled := effectstest.SearchEventsSince(g, from); n != 1 || !shuffled {
		t.Errorf("%d searches announced (shuffled %v), want 1 with its shuffle", n, shuffled)
	}
}

// Ruling on Aven Mindcensor: "the top four cards remain the same throughout
// the entire search."
func TestMindcensorShowsTheSameFourCardsToBothFinds(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.PushCatalogPermanent(g, opp.ID, "Aven Mindcensor", "Creature — Bird Wizard", oneSearchMindcensor, false)
	filler := game.Card{Name: "Filler", TypeLine: "Sorcery"}
	ids := oneSearchCast(t, g, "Cultivate", effectstest.C2875CultivateOracle,
		oneSearchBasic("Swamp"), filler, filler, oneSearchBasic("Island"), oneSearchBasic("Forest"))
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0])
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no prompt for the card to the hand")
	}
	if len(c.SearchCards) != 1 || c.SearchCards[0] != ids[3] {
		t.Errorf("%d cards offered, want only the Island: the Forest was fifth from the top", len(c.SearchCards))
	}
}

// Opposition Agent exiles each card found; the search still goes on to the
// next find, and the Agent's controller gets every card.
func TestOppositionAgentTakesEveryFindOfOneSearch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.PushCatalogPermanent(g, opp.ID, "Opposition Agent", "Creature — Human Rogue", effectstest.OppositionAgentOracle, false)
	ids := oneSearchCast(t, g, "Viewpoint Synchronization", oneSearchViewpoint, oneSearchBasic("Forest"), oneSearchBasic("Island"), oneSearchBasic("Swamp"))
	for i, id := range ids {
		c := effectstest.SearchChoiceFor(g, me.ID)
		if c == nil {
			t.Fatalf("the search stopped after %d of 3 cards", i)
		}
		if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{id}); err != nil {
			t.Fatalf("find %d: %v", i+1, err)
		}
		if !g.Exile.Contains(id) {
			t.Errorf("card %d was not exiled", i+1)
		}
	}
}
