package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_seek_cards_test.go — seam S8-30 (#6479): the seek event
// (game.EventSeek) and the cards that watch it, Vexyr, Ich-Tekik's Heir and
// Val, Marooned Surveyor, and Tasteful Offering's two-time boon that seeks.

const (
	s830Vexyr    = "b82f236d-76cf-4ec5-8521-a073c16e4176"
	s830Val      = "a9ddb7b1-98cc-4fbd-b8e2-09c5267d59a6"
	s830Tasteful = "dd267d98-bb85-47e2-a7e8-3e6658ceb183"
	s830Bounty   = "b13c23f2-ef59-4ea8-b3e9-e462868e46d6"
)

func s830Nonland(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Instant", ManaCost: "{U}"}
}

func s830Seeks(g *game.Game, player uuid.UUID) (n, found int) {
	g.WithWriteLock(func() {
		for _, ev := range g.Events {
			if ev.Kind == game.EventSeek && ev.Actor == player {
				n++
				found += ev.Amount
			}
		}
	})
	return n, found
}

func TestS830SeekEmitsOneEventPerSeekThatFoundACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	effectstest.GsSetLibrary(me, s830Nonland("Opt"), s830Nonland("Shock"), s830Nonland("Spell Pierce"))
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", s830Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n, found := s830Seeks(g, me.ID); n != 1 || found != 2 {
		t.Errorf("seek events %d finding %d cards, want one finding two", n, found)
	}
}

func TestS830SeekOfAnEmptyLibraryEmitsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	effectstest.GsSetLibrary(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", s830Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := s830Seeks(g, me.ID); n != 0 {
		t.Errorf("a seek that found nothing emitted %d seek events", n)
	}
}

func TestS830VexyrMakesAGolemPerSeekAndGolemsHaveVigilance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Vexyr, Ich-Tekik's Heir", "Legendary Creature — Phyrexian Artificer", s830Vexyr, false)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	effectstest.GsSetLibrary(me, s830Nonland("Opt"), s830Nonland("Shock"))
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", s830Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Phyrexian Golem", me.ID); n != 1 {
		t.Fatalf("%d Golems after one seek of two cards, want 1", n)
	}
	golem := effectstest.FindBattlefieldByName(g, "Phyrexian Golem")
	if !effectstest.HasKeywordOnBattlefield(t, g, golem, "vigilance") {
		t.Error("the Golem does not have vigilance")
	}
}

func TestS830VexyrIgnoresAnOpponentsSeek(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Vexyr, Ich-Tekik's Heir", "Legendary Creature — Phyrexian Artificer", s830Vexyr, false)
	effectstest.GsSetLibrary(me, s830Nonland("Opt"), s830Nonland("Shock"))
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", s830Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Phyrexian Golem", opp.ID); n != 0 {
		t.Errorf("Vexyr made %d Golems from an opponent's seek", n)
	}
}

func TestS830ValTriggersOnSeekAndInvestigateButNotOnAnOpponents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	val := effectstest.PushCatalogPermanent(g, me.ID, "Val, Marooned Surveyor", "Legendary Creature — Human Scout", s830Val, false)
	oppLife, myLife := opp.Life, me.Life
	g.WithWriteLock(func() {
		if err := g.InvestigateForEffect(me.ID, val, 1); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-2 || me.Life != myLife+2 {
		t.Fatalf("after an investigate: opponent %d (was %d), you %d (was %d)", opp.Life, oppLife, me.Life, myLife)
	}
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	effectstest.GsSetLibrary(me, s830Nonland("Opt"))
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", s830Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-4 || me.Life != myLife+4 {
		t.Fatalf("after a seek: opponent %d, you %d", opp.Life, me.Life)
	}
	g.WithWriteLock(func() {
		if err := g.InvestigateForEffect(opp.ID, uuid.Nil, 1); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-4 || me.Life != myLife+4 {
		t.Errorf("an opponent's investigate triggered Val: opponent %d, you %d", opp.Life, me.Life)
	}
}

func TestS830TastefulOfferingIsATwoTimeBoonThatSeeksOnSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	ids := effectstest.GsSetLibrary(me, s830Nonland("Opt"), s830Nonland("Shock"), s830Nonland("Spell Pierce"), game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.CastCatalogSpell(t, g, "Tasteful Offering", "Sorcery", s830Tasteful, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Food", me.ID); n != 1 {
		t.Fatalf("%d Food tokens, want 1", n)
	}
	if me.Emblems == nil || me.Emblems.Size() != 1 {
		t.Fatal("no boon")
	}
	for i := 0; i < 3; i++ {
		bear := effectstest.PushCreatureToBattlefieldForTest(g, me.ID, "Bear")
		effectstest.AvB9Sacrifice(t, g, bear)
		want := min(i+1, 2)
		if me.Hand.Size() != want {
			t.Fatalf("after sacrifice %d: hand %d, want %d", i+1, me.Hand.Size(), want)
		}
	}
	if me.Hand.Contains(ids[3]) {
		t.Error("the boon sought a land")
	}
	if me.Emblems.Size() != 0 {
		t.Error("the boon is still there after its second use")
	}
}
