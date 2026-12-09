package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// kallist_rhoka_test.go — S82 GAP11 batch k002 (#6479, seam S11-02): Kallist
// Rhoka's cast trigger exchanges copies with a permanent, through the real
// engine.

const kallistRhokaOracle = "ff7f4b1c-792f-483d-881c-eabc2cba9408"

func kallistCast(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Kallist Rhoka", TypeLine: "Legendary Creature — Human Wizard", ManaCost: "{3}{U}{B}",
		OracleID: kallistRhokaOracle, Power: 2, Toughness: 2, PrintedPTKnown: true, Colors: []string{"U", "B"},
		Keywords: []string{"prowess", "deathtouch"}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell Kallist Rhoka: %v", err)
	}
	return id
}

func kallistFind(g *game.Game, id uuid.UUID) (game.Card, game.ZoneKind) {
	var out game.Card
	var zone game.ZoneKind
	g.WithWriteLock(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			zone = z.Kind
			for _, c := range z.Cards {
				if c.InstanceID == id {
					out = c
				}
			}
		}
	})
	return out, zone
}

func TestKallistRhokaIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, kallistRhokaOracle, "Kallist Rhoka")
}

func TestKallistRhokaExchangesCopiesWithACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	kallist := kallistCast(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChooseCards(g, me.ID)
	if pick == nil {
		t.Fatal("the cast trigger asked for no choice")
	}
	if pick.ChooseMin != 0 {
		t.Errorf("the choice is not optional (min %d)", pick.ChooseMin)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{ogre}); err != nil {
		t.Fatalf("choosing the Ogre: %v", err)
	}
	if c, zone := kallistFind(g, kallist); zone != game.ZoneStack || c.Name != "Ogre" {
		t.Fatalf("the spell is %q in %s, want a copy of the Ogre on the stack", c.Name, zone)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, zone := kallistFind(g, kallist)
	if zone != game.ZoneBattlefield || c.Name != "Ogre" || c.Controller != me.ID {
		t.Fatalf("CR 400.7a: Kallist Rhoka entered as %q in %s", c.Name, zone)
	}
	if pw, tg := effectstest.EffectivePTOf(t, g, kallist); pw != 5 || tg != 5 {
		t.Errorf("the copy is %d/%d, want the Ogre's 5/5", pw, tg)
	}
	o, _ := kallistFind(g, ogre)
	if o.Name != "Kallist Rhoka" || o.Controller != opp.ID {
		t.Fatalf("the Ogre is %q, want a copy of Kallist Rhoka", o.Name)
	}
	if pw, tg := effectstest.EffectivePTOf(t, g, ogre); pw != 2 || tg != 2 {
		t.Errorf("the Ogre is %d/%d, want Kallist Rhoka's 2/2", pw, tg)
	}
	if !effectstest.HasKeywordOf(g, ogre, "deathtouch") {
		t.Error("the copy of Kallist Rhoka has no deathtouch")
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, kallist); err != nil {
		t.Fatal(err)
	}
	if c, _ = kallistFind(g, kallist); c.Name != "Kallist Rhoka" {
		t.Errorf("CR 400.7: in the graveyard it is %q", c.Name)
	}
}

func TestKallistRhokaMayChooseNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	kallist := kallistCast(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone := kallistFind(g, kallist); zone != game.ZoneBattlefield || c.Name != "Kallist Rhoka" {
		t.Fatalf("entered as %q in %s", c.Name, zone)
	}
	if o, _ := kallistFind(g, ogre); o.Name != "Ogre" {
		t.Errorf("the Ogre became %q", o.Name)
	}
}

func TestKallistRhokaCounteredStillMakesThePermanentACopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	kallist := kallistCast(t, g)
	g.WithWriteLock(func() {
		if err := g.CounterTargetForEffect(kallist); err != nil {
			t.Fatalf("countering: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, ogre)
	if c, zone := kallistFind(g, kallist); zone != game.ZoneGraveyard || c.Name != "Kallist Rhoka" {
		t.Fatalf("the countered card is %q in %s", c.Name, zone)
	}
	if o, _ := kallistFind(g, ogre); o.Name != "Kallist Rhoka" {
		t.Errorf("CR 608.2h: the Ogre is %q, want a copy of Kallist Rhoka from its last-known values", o.Name)
	}
}

func TestKallistRhokaBecomesAPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	walker := game.NewCard("Test Walker", opp.ID)
	walker.TypeLine = "Legendary Planeswalker — Test"
	walker.StartingLoyalty = 4
	walker.Counters = map[string]int{game.CounterLoyalty: 4}
	g.WithWriteLock(func() { g.Battlefield.PushTop(walker) })
	kallist := kallistCast(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, walker.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	c, zone := kallistFind(g, kallist)
	if zone != game.ZoneBattlefield || c.Name != "Test Walker" || !c.IsPlaneswalker() || c.IsCreature() {
		t.Fatalf("entered as %q (%s) in %s", c.Name, c.TypeLine, zone)
	}
	if got := c.Counters[game.CounterLoyalty]; got != 4 {
		t.Errorf("entered with %d loyalty, want 4", got)
	}
	if w, _ := kallistFind(g, walker.InstanceID); w.Name != "Kallist Rhoka" || !w.IsCreature() {
		t.Errorf("the planeswalker is %q", w.Name)
	}
}
