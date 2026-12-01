package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c024_cards_test.go — S82 OLD gap batch c024 (#5607, #5617, #5618,
// #5619, #5624, #5626). Every test plays the real catalog entry through the
// engine. Thieves' Auction and Zur's Weirding were already on develop (S82
// roll-up 63); their behaviour tests live with that implementation.

const (
	oldC024Legion      = "34a8a658-a5f6-406f-99d8-c32ea2e26202"
	oldC024Auction     = "230ee0b4-eb75-457f-b171-72d585cfb5aa"
	oldC024Weirding    = "c6eaa147-3566-43a9-999a-d58b877496f5"
	oldC024Inflame     = "8426bdb6-b002-4d27-9eaf-d7f8353aa7e8"
	oldC024Evincar     = "e32c0de7-132d-4a39-85fb-da0ed1132878"
	oldC024Silverglade = "a6d5d164-a06a-4383-b9d2-a7a33400631d"
	oldC024Offensive   = "25cb5c86-83cd-4a06-b0d1-a0f6fc9158a6"
	oldC024LayWaste    = "04cc9d99-69a9-499b-91bc-f2f30d217bdd"
	oldC024Anarchist   = "82b9ad93-df75-4417-9746-798db8fe6ba0"
	oldC024Cartog      = "50d33663-5d83-4e3c-9ed7-074fe29a9fc8"
)

func TestOldC024CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC024Legion: "Severed Legion", oldC024Auction: "Thieves' Auction", oldC024Weirding: "Zur's Weirding",
		oldC024Inflame: "Inflame", oldC024Evincar: "Ascendant Evincar", oldC024Silverglade: "Silverglade Elemental",
		oldC024Offensive: "Goblin Offensive", oldC024LayWaste: "Lay Waste", oldC024Anarchist: "Anarchist",
		oldC024Cartog: "Cartographer",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldC024SeveredLegionHasFear(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Severed Legion", "Creature — Zombie", oldC024Legion, 2, 2)
	effectstest.AssertKeywords(t, g, id, "fear")
}

func TestOldC024GoblinOffensiveMakesXGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Goblin Offensive", TypeLine: "Sorcery", OracleID: oldC024Offensive,
		ManaCost: "{X}{1}{R}{R}", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
	effectstest.AddPool(t, g, me.ID, "{C}{C}{C}{R}{R}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Goblin" && c.Controller == me.ID {
			n++
			if c.Power != 1 || c.Toughness != 1 || !c.HasColor("R") {
				t.Errorf("token is %d/%d %v, want a 1/1 red Goblin", c.Power, c.Toughness, c.Colors)
			}
		}
	}
	if n != 2 {
		t.Errorf("%d Goblin tokens for X=2, want 2", n)
	}
}

func TestOldC024AscendantEvincarPumpsBlackAndShrinksTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	evincar := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ascendant Evincar", TypeLine: "Legendary Creature — Phyrexian Vampire Noble",
		OracleID: oldC024Evincar, Colors: []string{"B"}, Power: 3, Toughness: 3, Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
	black := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Zombie", TypeLine: "Creature — Zombie",
		Colors: []string{"B"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	green := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Elf", TypeLine: "Creature — Elf",
		Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	colorless := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	for _, row := range []struct {
		name string
		id   uuid.UUID
		p, t int
	}{{"Evincar itself", evincar, 3, 3}, {"another black creature", black, 3, 3}, {"a green creature", green, 1, 1}, {"a colorless creature", colorless, 2, 2}} {
		if p, th := effectstest.PtOf(t, g, row.id); p != row.p || th != row.t {
			t.Errorf("%s is %d/%d, want %d/%d", row.name, p, th, row.p, row.t)
		}
	}
	effectstest.AssertKeywords(t, g, evincar, "flying")
}

func TestOldC024LayWasteDestroysALandAndCycles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	land := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	rock := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	if err := effectstest.CastCatalogSpellErr(t, g, "Lay Waste", "Sorcery", oldC024LayWaste, effectstest.CardRefs(rock)); err == nil {
		t.Fatal("a nonland permanent was accepted as the target")
	}
	effectstest.CastCatalogSpell(t, g, "Lay Waste", "Sorcery", oldC024LayWaste, effectstest.CardRefs(land))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land survived")
	}
	effectstest.UsgB4Cycles(t, "Lay Waste", "Sorcery", oldC024LayWaste)
}

func TestOldC024InflameHitsOnlyCreaturesAlreadyDealtDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	hurt := effectstest.B12Creature(g, opp.ID, "Hurt", "Creature — Bear", 2, 2)
	fresh := effectstest.B12Creature(g, opp.ID, "Fresh", "Creature — Bear", 2, 2)
	effectstest.Damage(t, g, src, hurt, 1)
	effectstest.CastCatalogSpell(t, g, "Inflame", "Instant", oldC024Inflame, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(hurt) {
		t.Error("a creature dealt damage this turn survived 2 more")
	}
	if !g.Battlefield.Contains(fresh) {
		t.Error("a creature not dealt damage this turn died")
	}
}

func TestOldC024AnarchistAndCartographerMayReturnTheirCard(t *testing.T) {
	for _, row := range []struct {
		name, typeLine, oracle string
		card, cardType         string
		wrong                  string
	}{
		{"Anarchist", "Creature — Human Wizard", oldC024Anarchist, "Sorcery", "Sorcery", "Instant"},
		{"Cartographer", "Creature — Human", oldC024Cartog, "Land", "Basic Land — Forest", "Creature — Bear"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		want := effectstest.GraveyardCardOf(g, me, "Wanted", row.cardType, "", "")
		wrong := effectstest.GraveyardCardOf(g, me, "Wrong", row.wrong, "", "")
		effectstest.CastHoldCreature(t, g, row.name, row.typeLine, row.oracle, 2, 2)
		effectstest.B04WaitForPick(t, g, me.ID)
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil && effectstest.HasID(p.PickTargetCards, wrong) {
			t.Errorf("%s: a card of the wrong type is offered", row.name)
		}
		effectstest.PickCard(t, g, me.ID, want)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if !me.Hand.Contains(want) {
			t.Errorf("%s: the card was not returned to hand", row.name)
		}
		if me.Hand.Contains(wrong) {
			t.Errorf("%s: the wrong card was returned", row.name)
		}
	}
}

func TestOldC024SilvergladeElementalFetchesAnyForestCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"},
		game.Card{Name: "Stomping Ground", TypeLine: "Land — Mountain Forest"},
		game.Card{Name: "Forest Giant", TypeLine: "Creature — Giant"})
	effectstest.CastHoldCreature(t, g, "Silverglade Elemental", "Creature — Elemental", oldC024Silverglade, 4, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if err := trySearchPick(t, g, me.ID, ids[0]); err == nil {
		t.Error("a Plains was accepted as a Forest card")
	}
	if err := trySearchPick(t, g, me.ID, ids[2]); err == nil {
		t.Error("a creature card was accepted as a Forest card")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, ids[1])
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(ids[1]) {
		t.Fatal("the Forest card did not enter")
	}
	if effectstest.TappedOnBattlefield(t, g, ids[1]) {
		t.Error("the Forest entered tapped")
	}
}

func trySearchPick(t *testing.T, g *game.Game, chooser, pick uuid.UUID) error {
	t.Helper()
	c := effectstest.SearchChoiceFor(g, chooser)
	if c == nil {
		t.Fatal("no search prompt")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	return g.ResolveSearchLibrary(c.ID, chooser, []uuid.UUID{pick})
}
