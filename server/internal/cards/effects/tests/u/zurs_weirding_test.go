package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// zurs_weirding_test.go — Zur's Weirding (8ED, S82, #5607), played through
// the real catalog entry: a draw replaced by a reveal, then any other player
// may pay 2 life to put the card into the graveyard instead of it being drawn.

const zursWeirdingOracle = "c6eaa147-3566-43a9-999a-d58b877496f5"

func TestZursWeirdingIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(zursWeirdingOracle)
	if !ok || spec.Name != "Zur's Weirding" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// zursTable is four players, the active one controlling Zur's Weirding, in
// the precombat main phase.
func zursTable(t *testing.T) (*game.Game, []*game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Zur's Weirding", "Enchantment", zursWeirdingOracle, false)
	order := make([]*game.Player, 0, len(g.Seats))
	for i := range g.Seats {
		order = append(order, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)])
	}
	return g, order
}

func zursDrawEvents(g *game.Game, card uuid.UUID) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventDrawCard && ev.CardID == card {
			n++
		}
	}
	return n
}

// Players play with their hands revealed: every player's, the controller's
// too (ADR 0199).
func TestZursWeirdingRevealsEveryHand(t *testing.T) {
	g, p := zursTable(t)
	g.WithWriteLock(func() {
		for _, pl := range p {
			if len(g.HandRevealedLocked(pl.ID)) == 0 {
				t.Errorf("seat %s's hand is not revealed", pl.Name)
			}
		}
	})
}

// CR 614.11 / CR 101.4: the drawer reveals the card; the other players are
// asked in APNAP order, the drawer never. The first to pay 2 life puts the
// card into its owner's graveyard: it is not drawn.
func TestZursWeirdingAnotherPlayerPaysTwoLifeToMillTheCard(t *testing.T) {
	g, p := zursTable(t)
	me := p[0]
	top := effectstest.TopOfLibrary(me, "Top Spell", "Sorcery", "{1}")
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Hand.Contains(top) || zursDrawEvents(g, top) != 0 {
		t.Fatal("the card was drawn before anyone answered")
	}
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("the drawer was offered the 2 life: \"any other player\"")
	}
	effectstest.AnswerPayUnless(t, g, p[1].ID, false)
	if effectstest.HasPayUnlessFor(g, p[3].ID) {
		t.Fatal("the fourth seat was asked before the third")
	}
	life := p[2].Life
	effectstest.AnswerPayUnless(t, g, p[2].ID, true)
	if p[2].Life != life-2 {
		t.Fatalf("the payer's life is %d, want %d", p[2].Life, life-2)
	}
	if effectstest.HasPayUnlessFor(g, p[3].ID) {
		t.Fatal("the fourth seat was asked after a player paid")
	}
	if !me.Graveyard.Contains(top) || me.Hand.Size() != hand || zursDrawEvents(g, top) != 0 {
		t.Fatalf("graveyard %v, hand %d (was %d), drawn %d: want the card milled and nothing drawn",
			me.Graveyard.Contains(top), me.Hand.Size(), hand, zursDrawEvents(g, top))
	}
}

// "Otherwise, that player draws a card": nobody pays, the card is drawn, and
// that draw is not replaced by this Weirding again (CR 614.5).
func TestZursWeirdingNobodyPaysAndThePlayerDraws(t *testing.T) {
	g, p := zursTable(t)
	me := p[0]
	top := effectstest.TopOfLibrary(me, "Top Spell", "Sorcery", "{1}")
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	for _, pl := range p[1:] {
		effectstest.AnswerPayUnless(t, g, pl.ID, false)
	}
	if !me.Hand.Contains(top) || zursDrawEvents(g, top) != 1 {
		t.Fatalf("hand %v, drawn %d: want the card drawn once", me.Hand.Contains(top), zursDrawEvents(g, top))
	}
	for _, pl := range p {
		if effectstest.HasPayUnlessFor(g, pl.ID) {
			t.Fatalf("%s was asked again: the modified draw was replaced a second time", pl.Name)
		}
	}
}

// Every player's draws are replaced, and the Weirding's controller is one of
// the "other players" for an opponent's draw.
func TestZursWeirdingReplacesAnOpponentsDraw(t *testing.T) {
	g, p := zursTable(t)
	opp := p[1]
	top := effectstest.TopOfLibrary(opp, "Their Spell", "Instant", "{U}")
	if err := g.DrawCard(opp.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Fatal("the drawer was offered the 2 life")
	}
	effectstest.AnswerPayUnless(t, g, p[0].ID, true)
	if !opp.Graveyard.Contains(top) || opp.Hand.Contains(top) {
		t.Fatal("the opponent's card was not put into their graveyard")
	}
}

// CR 119.4: a player with less than 2 life can't pay it.
func TestZursWeirdingAPlayerWithOneLifeCannotPay(t *testing.T) {
	g, p := zursTable(t)
	me := p[0]
	g.WithWriteLock(func() {
		for _, pl := range p[1:] {
			pl.Life = 1
		}
	})
	top := effectstest.TopOfLibrary(me, "Top Spell", "Sorcery", "{1}")
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	for _, pl := range p[1:] {
		if c := effectstest.PayUnlessFor(g, pl.ID); c != nil {
			if err := g.ResolvePayUnless(c.ID, pl.ID, true); err == nil && pl.Life != 1 {
				t.Fatalf("%s paid 2 life from 1", pl.Name)
			}
			if effectstest.HasPayUnlessFor(g, pl.ID) {
				effectstest.AnswerPayUnless(t, g, pl.ID, false)
			}
		}
	}
	if !me.Hand.Contains(top) || me.Graveyard.Contains(top) {
		t.Fatal("with nobody able to pay, the card was not drawn")
	}
}

// "Draw two cards": each card is revealed and offered in turn (CR 121.6b),
// and a table waiting on the offer is a restore point.
func TestZursWeirdingDrawTwoAsksPerCardAndSurvivesARestore(t *testing.T) {
	g, p := zursTable(t)
	me := p[0]
	under := effectstest.TopOfLibrary(me, "Under", "Instant", "{U}")
	over := effectstest.TopOfLibrary(me, "Over", "Sorcery", "{1}")
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatalf("draw two: %v", err)
		}
	})
	effectstest.AnswerPayUnless(t, g, p[1].ID, true)
	if !me.Graveyard.Contains(over) {
		t.Fatal("the first card was not milled")
	}
	if me.Hand.Contains(under) {
		t.Fatal("the second card was drawn without its own offer")
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	me = g.Seats[g.Turn.ActiveSeat]
	for i := 1; i < len(g.Seats); i++ {
		effectstest.AnswerPayUnless(t, g, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)].ID, false)
	}
	if !me.Hand.Contains(under) || me.Graveyard.Contains(under) {
		t.Fatal("after the restore, the second card was not drawn")
	}
}
