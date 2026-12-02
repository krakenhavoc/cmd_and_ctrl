package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_singing_towers_test.go — Singing Towers of Darillium
// (Doctor Who, #5473, S82 GAP5 seams group D).

var seam5SingingTowers = effectstest.PlaneFixture{Oracle: "99fb2128-61fc-45a6-a3f8-b116c3eb2c3d", Name: "Singing Towers of Darillium", TypeLine: "Plane — Darillium"}

func TestSeam5SingingTowersIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5SingingTowers)
}

func seam5HandCard(p *game.Player, name, typeLine, mana string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: mana, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	return id
}

// seam5Foretells is the foretell offers on a hand card, "cost|cast cost".
func seam5Foretells(g *game.Game, p *game.Player, id uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() {
		var card game.Card
		for _, c := range p.Hand.Cards {
			if c.InstanceID == id {
				card = c
			}
		}
		for _, sa := range g.SpecialActionsOfferedLocked(p.ID, card, game.ZoneHand) {
			if sa.Kind == game.SpecialActionForetell {
				out = append(out, sa.Cost+"|"+sa.CastCost)
			}
		}
	})
	return out
}

func seam5Foretell(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) {
	t.Helper()
	p.ManaPool.AddMana(game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	if err := g.PerformSpecialAction(p.ID, id, game.SpecialActionForetell, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("foretell: %v", err)
	}
	if !g.Exile.Contains(id) {
		t.Fatal("the foretold card is not in exile")
	}
}

func TestSeam5SingingTowersGivesYourHandForetellAtManaCostLessTwo(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5SingingTowers)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var bear, gold, land, theirs uuid.UUID
	g.WithWriteLock(func() {
		bear = seam5HandCard(me, "Bear", "Creature — Bear", "{3}{G}")
		gold = seam5HandCard(me, "Gold", "Creature — Knight", "{B}{B}")
		land = seam5HandCard(me, "Forest", "Basic Land — Forest", "")
		theirs = seam5HandCard(opp, "Their Bear", "Creature — Bear", "{3}{G}")
	})
	if got := seam5Foretells(g, me, bear); len(got) != 1 || got[0] != "{2}|{1}{G}" {
		t.Errorf("Bear offers %v, want foretell {2} with the foretell cost {1}{G}", got)
	}
	if got := seam5Foretells(g, me, gold); len(got) != 1 || got[0] != "{2}|{B}{B}" {
		t.Errorf("Gold offers %v, want the coloured mana kept: {B}{B}", got)
	}
	if got := seam5Foretells(g, me, land); len(got) != 0 {
		t.Errorf("a land was offered foretell: %v", got)
	}
	if got := seam5Foretells(g, opp, theirs); len(got) != 0 {
		t.Errorf("a player who is not the planar controller was offered foretell: %v", got)
	}

	// Foretold now, cast on a later turn for {1}{G}, after the plane has
	// gone face down: the foretell cost was fixed as it was foretold.
	seam5Foretell(t, g, me, bear)
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := seam5Foretells(g, me, gold); len(got) != 0 {
		t.Errorf("foretell is still offered with the plane face down: %v", got)
	}
	g.WithWriteLock(func() { g.Turn.Seq++ })
	me.ManaPool.AddMana(game.ManaToken{Color: "G"})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, FromZone: "exile", AlternativeCost: game.AltCostKeyForetell}); err == nil {
		t.Fatal("cast the foretold card for {G}")
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, FromZone: "exile", AlternativeCost: game.AltCostKeyForetell}); err != nil {
		t.Fatalf("cast the foretold card for {1}{G}: %v", err)
	}
}

func TestSeam5SingingTowersChaosCastsOneForetoldCardFree(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5SingingTowers)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var first, second, later uuid.UUID
	g.WithWriteLock(func() {
		first = seam5HandCard(me, "First Bear", "Creature — Bear", "{4}{G}")
		second = seam5HandCard(me, "Second Bear", "Creature — Bear", "{4}{G}")
		later = seam5HandCard(me, "Later Bear", "Creature — Bear", "{4}{G}")
	})
	seam5Foretell(t, g, me, first)
	seam5Foretell(t, g, me, second)

	// A blank does nothing: a card foretold this turn cannot be cast.
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, first, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("cast a foretold card free without chaos")
	}

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// Foretold after the chaos ability resolved: still "a foretold card
	// you own" this turn.
	seam5Foretell(t, g, me, later)
	if err := g.CastSpell(me.ID, later, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("cast a foretold card without paying its mana cost: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(later) {
		t.Fatal("the free foretold creature is not on the battlefield")
	}
	if err := g.CastSpell(me.ID, second, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("cast a second foretold card free: the chaos ability lets you cast one")
	}
}

func TestSeam5SingingTowersChaosIsOnlyForYourOwnForetoldCardsAndThisTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5SingingTowers)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var mine, plain uuid.UUID
	g.WithWriteLock(func() {
		mine = seam5HandCard(me, "My Bear", "Creature — Bear", "{4}{G}")
	})
	seam5Foretell(t, g, me, mine)
	plain = effectstest.PushExiledCard(g, me.ID, "Face-Up Exiled Bear", "Creature — Bear", false)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("cast a face-up exiled card that is not foretold")
	}
	if err := g.CastSpell(opp.ID, mine, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("an opponent cast the planar controller's foretold card")
	}
	effectstest.ToNextUpkeep(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	effectstest.EndTurn(t, g)
	if g.Seats[g.Turn.ActiveSeat].ID != me.ID {
		t.Fatalf("not back on the planar controller's turn")
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, mine, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Fatal("the free cast outlived the turn")
	}
}
