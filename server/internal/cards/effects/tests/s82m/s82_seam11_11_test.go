package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_11_test.go — S82 GAP11 seam S11-11 and batch k011 (#6479): a
// static that works in every zone while its card is your commander (The
// Goblin Mastermind). Each test plays the real catalog entry.

const s1111Mastermind = "6662d30d-6ca5-4c32-a1c1-43fe4de2b96b"

func s1111Card(g *game.Game, id uuid.UUID) game.Card {
	var out game.Card
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			out = c
		}
	})
	return out
}

func s1111KindredGoblin(c game.Card) bool {
	return c.HasCardType("kindred") && c.HasSubtype("Goblin")
}

func s1111MastermindCard(owner uuid.UUID, commander bool) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "The Goblin Mastermind", TypeLine: "Legendary Creature — Goblin Wizard",
		ManaCost: "{2}{B}{R}", Power: 3, Toughness: 3, PrintedPTKnown: true, OracleID: s1111Mastermind,
		Owner: owner, Controller: owner, IsCommander: commander}
}

// s1111Board is a land on the battlefield, a card in the hand and one in the
// library for `me`, and a land on the battlefield and a hand card for `opp`.
type s1111Board struct {
	land, hand, lib, theirLand, theirHand uuid.UUID
}

func s1111Setup(g *game.Game, me, opp *game.Player) s1111Board {
	var b s1111Board
	b.land = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	b.theirLand = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: opp.ID, Controller: opp.ID})
	b.lib = uuid.New()
	g.WithWriteLock(func() {
		b.hand = effectstest.HandCard(me, "Shock", "Instant")
		b.theirHand = effectstest.HandCard(opp, "Their Shock", "Instant")
		me.Library.PushTop(game.Card{InstanceID: b.lib, Name: "Bauble", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	})
	return b
}

func s1111Expect(t *testing.T, g *game.Game, b s1111Board, mine bool) {
	t.Helper()
	for _, id := range []uuid.UUID{b.land, b.hand, b.lib} {
		if c := s1111Card(g, id); s1111KindredGoblin(c) != mine {
			t.Errorf("%s: Kindred Goblin = %v, want %v (types %v)", c.Name, !mine, mine, c.Effective().Types)
		}
	}
	for _, id := range []uuid.UUID{b.theirLand, b.theirHand} {
		if c := s1111Card(g, id); s1111KindredGoblin(c) {
			t.Errorf("the opponent's %s is a Kindred Goblin", c.Name)
		}
	}
}

// On the battlefield: permanents you control, and cards you own in a hand and
// a library, are Kindred Goblins as well as what they were; an opponent's are
// not. Without the Mastermind nothing is.
func TestS1111MastermindOnTheBattlefieldMakesYoursKindredGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	b := s1111Setup(g, me, opp)
	g.RunStateChecksForTest()
	s1111Expect(t, g, b, false)
	effectstest.PushBattlefieldCardWithTimestamp(g, s1111MastermindCard(me.ID, false))
	g.RunStateChecksForTest()
	s1111Expect(t, g, b, true)
	if c := s1111Card(g, b.land); !c.HasCardType("land") || !c.HasSubtype("Mountain") {
		t.Error("the Mountain lost its own types")
	}
}

// As your commander in the command zone it works there too, though you
// control no Mastermind; a card drawn afterwards (a new object, CR 400.7) is
// a Kindred Goblin in its new zone.
func TestS1111MastermindWorksFromTheCommandZoneAsYourCommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	b := s1111Setup(g, me, opp)
	g.WithWriteLock(func() { me.Command.PushTop(s1111MastermindCard(me.ID, true)) })
	g.BumpLayerVersionForTest()
	g.RunStateChecksForTest()
	s1111Expect(t, g, b, true)
	top := me.Library.Cards[len(me.Library.Cards)-1].InstanceID
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	if c := s1111Card(g, top); !s1111KindredGoblin(c) {
		t.Errorf("the drawn %s is not a Kindred Goblin in the hand", c.Name)
	}
}

// Your commander works from the graveyard as well; a Mastermind that is not
// a commander does nothing from there.
func TestS1111MastermindInTheGraveyardOnlyAsYourCommander(t *testing.T) {
	for _, commander := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		b := s1111Setup(g, me, opp)
		g.WithWriteLock(func() { me.Graveyard.PushTop(s1111MastermindCard(me.ID, commander)) })
		g.BumpLayerVersionForTest()
		g.RunStateChecksForTest()
		s1111Expect(t, g, b, commander)
	}
}

// Another player's commander gives you nothing: the "you" of a commander off
// the battlefield is its owner.
func TestS1111AnOpponentsMastermindCommanderIsTheirs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	b := s1111Setup(g, me, opp)
	g.WithWriteLock(func() { opp.Command.PushTop(s1111MastermindCard(opp.ID, true)) })
	g.BumpLayerVersionForTest()
	g.RunStateChecksForTest()
	for _, id := range []uuid.UUID{b.land, b.hand, b.lib} {
		if c := s1111Card(g, id); s1111KindredGoblin(c) {
			t.Errorf("my %s became a Kindred Goblin from the opponent's commander", c.Name)
		}
	}
	for _, id := range []uuid.UUID{b.theirLand, b.theirHand} {
		if c := s1111Card(g, id); !s1111KindredGoblin(c) {
			t.Errorf("the opponent's %s is not a Kindred Goblin", c.Name)
		}
	}
}

// A spell you cast is a Kindred Goblin on the stack while the Mastermind is
// your commander.
func TestS1111MastermindMakesYourSpellsKindredGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.Command.PushTop(s1111MastermindCard(me.ID, true)) })
	g.BumpLayerVersionForTest()
	id := effectstest.CastFromHandForTest(t, g, me, "Ornithopter", "Artifact Creature — Thopter", "{0}", "", game.CastSpellParams{})
	var spell game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Stack.Cards {
			if c.InstanceID == id {
				spell = c
			}
		}
	})
	if spell.InstanceID != id {
		t.Fatal("the spell is not on the stack")
	}
	if !s1111KindredGoblin(spell) || !spell.HasSubtype("Thopter") {
		t.Errorf("the spell on the stack is not a Kindred Goblin Thopter (types %v)", spell.Effective().Types)
	}
}

// s1111Pool is a catalog card pool of the six Goblins.
type s1111Pool struct{ cards []game.Card }

func (p s1111Pool) CatalogCardFacts() []game.CatalogCardFacts {
	var out []game.CatalogCardFacts
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p s1111Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

var s1111Goblins = map[string]string{
	"c18013e4-0b99-44e3-a2b2-027ace68723a": "Skirk Prospector",
	"213fbbdd-f1bc-4bba-9124-7b26e9a706c8": "Goblin Lackey",
	"4d74d12b-1ffb-482f-8bac-635a8d4d32e9": "Goblin Piledriver",
	"39882df0-c20f-469d-94ba-1617224e71a1": "Goblin Warchief",
	"56508ae7-6013-4149-8935-96b8d5091baa": "Boggart Harbinger",
	"4100e486-0d27-436c-8429-76bc2c1a26ab": "Goblin Ringleader",
}

// Combat damage to a player makes one token copy of one of the six Goblins.
func TestS1111MastermindCombatDamageMakesARandomGoblinCopy(t *testing.T) {
	var cs []game.Card
	for id, name := range s1111Goblins {
		cs = append(cs, game.Card{Name: name, OracleID: id, TypeLine: "Creature — Goblin", Power: 1, Toughness: 1})
	}
	prev := game.CatalogCardPool
	game.CatalogCardPool = s1111Pool{cs}
	t.Cleanup(func() { game.CatalogCardPool = prev })

	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mm := s1111MastermindCard(me.ID, false)
	effectstest.PushBattlefieldCardWithTimestamp(g, mm)
	effectstest.TrekB25ToCombatDamage(t, g, opp.ID, mm.InstanceID)
	effectstest.MonSettle(t, g)
	var toks []string
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Controller == me.ID {
				toks = append(toks, c.Name)
			}
		}
	})
	if len(toks) != 1 {
		t.Fatalf("tokens after combat damage: %v, want one", toks)
	}
	found := false
	for _, n := range s1111Goblins {
		found = found || n == toks[0]
	}
	if !found {
		t.Errorf("the token is %q, not one of the six Goblins", toks[0])
	}
}

func TestS1111MastermindIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, s1111Mastermind, "The Goblin Mastermind")
}
