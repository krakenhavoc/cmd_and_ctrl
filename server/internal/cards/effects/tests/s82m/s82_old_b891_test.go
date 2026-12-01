package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b891_test.go — Arabian Nights, batch 891 (#5641): card draw and library.

const (
	oldB891Lamp    = "2aa2f96b-5784-4767-b9ea-b8d9222cb1de"
	oldB891Ring    = "737db899-dcdb-48f9-8d30-cbbce3ae3434"
	oldB891Bird    = "89f5b21c-18da-4071-bc42-9cdc433734bf"
	oldB891Maruf   = "c79b9187-cbfe-43a0-bdc8-4f7e0d215607"
	oldB891Asp     = "da7bc9d6-a0cc-407a-bed9-d677c2dd74f2"
	oldB891Sindbad = "dc81069b-b2cf-44b3-98fc-45bb24b815cb"
)

func TestOldB891EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB891Lamp: "Aladdin's Lamp", oldB891Ring: "Jandor's Ring", oldB891Bird: "Jeweled Bird",
		oldB891Maruf: "Ring of Ma'rûf", oldB891Asp: "Nafs Asp", oldB891Sindbad: "Sindbad",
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

func oldB891Activate(g *game.Game, p *game.Player, src uuid.UUID, params game.ActivateAbilityParams) error {
	params.Strict = true
	return g.ActivateCatalogAbility(p.ID, src, 0, params)
}

func oldB891Top(g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	return effectstest.P8LibraryTop(g, p, game.Card{Name: name, TypeLine: typeLine})
}

func oldB891InHand(p *game.Player, id uuid.UUID) bool {
	for _, c := range p.Hand.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

func TestOldB891NafsAspDrainsAtTheirDrawStepUnlessPaid(t *testing.T) {
	for _, pay := range []bool{false, true} {
		name := "unpaid"
		if pay {
			name = "paid"
		}
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			asp := effectstest.BlbB1Push(g, me.ID, "Nafs Asp", "Creature — Snake", oldB891Asp, 1, 1)
			effectstest.SeedLand(g, opp.ID, "Forest", "Basic Land — Forest", "")
			effectstest.P2Ping(t, g, asp, opp.ID, 1)
			effectstest.PassPriorityAroundTable(t, g)
			life := effectstest.LifeOf(g, opp.ID)
			if life != 39 && life != 19 {
				t.Logf("life after the 1 damage: %d", life)
			}
			if pay {
				var id uuid.UUID
				for _, dt := range g.DelayedTriggers {
					if dt != nil && dt.PayToCancel != nil {
						id = dt.ID
					}
				}
				if id == uuid.Nil {
					t.Fatal("no delayed trigger with a payment")
				}
				if err := g.PerformSpecialAction(opp.ID, id, game.SpecialActionPayToCancel, game.SpecialActionParams{Strict: true, AutoTap: true}); err != nil {
					t.Fatalf("pay {1}: %v", err)
				}
			}
			effectstest.AdvanceToStepOf(t, g, 1, game.StepDraw)
			effectstest.PassPriorityAroundTable(t, g)
			want := life - 1
			if pay {
				want = life
			}
			if got := effectstest.LifeOf(g, opp.ID); got != want {
				t.Errorf("life %d after their draw step, want %d", got, want)
			}
		})
	}
}

func TestOldB891JandorsRingDiscardsTheLastCardDrawnAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ring := effectstest.PushCatalogPermanent(g, me.ID, "Jandor's Ring", "Artifact", oldB891Ring, false)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := oldB891Activate(g, me, ring, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with no card drawn this turn")
	}
	first := oldB891Top(g, me, "First", "Creature — Bear")
	last := oldB891Top(g, me, "Last", "Creature — Bear")
	next := oldB891Top(g, me, "Next", "Creature — Bear")
	_ = first
	for _, want := range []uuid.UUID{next, last} {
		if err := g.DrawCard(me.ID); err != nil {
			t.Fatalf("draw: %v", err)
		}
		if !oldB891InHand(me, want) {
			t.Fatal("did not draw the card put on top")
		}
	}
	// The last card drawn is "Last"; "Next" was drawn first.
	if err := oldB891Activate(g, me, ring, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{last}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if oldB891InHand(me, last) {
		t.Error("the last card drawn is still in hand")
	}
	if !oldB891InHand(me, next) {
		t.Error("an earlier card was discarded")
	}
	if !oldB891InHand(me, first) {
		t.Error("the Ring drew no card")
	}
	if effectstest.TappedOnBattlefield(t, g, ring) == false {
		t.Error("the Ring did not tap")
	}
}

func TestOldB891SindbadKeepsLandsAndDiscardsTheRest(t *testing.T) {
	for _, land := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		sind := effectstest.PushCatalogPermanent(g, me.ID, "Sindbad", "Creature — Human", oldB891Sindbad, false)
		typeLine := "Creature — Bear"
		if land {
			typeLine = "Basic Land — Forest"
		}
		top := oldB891Top(g, me, "Top", typeLine)
		if err := oldB891Activate(g, me, sind, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := oldB891InHand(me, top); got != land {
			t.Errorf("land=%v: the drawn card is in hand = %v", land, got)
		}
		inYard := false
		for _, c := range me.Graveyard.Cards {
			inYard = inYard || c.InstanceID == top
		}
		if inYard == land {
			t.Errorf("land=%v: the drawn card is in the graveyard = %v", land, inYard)
		}
	}
}

func TestOldB891JeweledBirdTapsAndDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bird := effectstest.PushCatalogPermanent(g, me.ID, "Jeweled Bird", "Artifact", oldB891Bird, false)
	hand, lib := me.Hand.Size(), me.Library.Size()
	if err := oldB891Activate(g, me, bird, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.TappedOnBattlefield(t, g, bird) {
		t.Error("the Bird did not tap")
	}
	if me.Hand.Size() != hand || me.Library.Size() != lib {
		t.Errorf("hand %d -> %d, library %d -> %d: the inert ante text drew a card", hand, me.Hand.Size(), lib, me.Library.Size())
	}
	if !g.Battlefield.Contains(bird) {
		t.Error("the Bird left the battlefield")
	}
}

func TestOldB891LampLooksAtXKeepsOneAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	lamp := effectstest.PushCatalogPermanent(g, me.ID, "Aladdin's Lamp", "Artifact", oldB891Lamp, false)
	c := oldB891Top(g, me, "C", "Creature — Bear")
	b := oldB891Top(g, me, "B", "Creature — Bear")
	a := oldB891Top(g, me, "A", "Creature — Bear")
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := oldB891Activate(g, me, lamp, game.ActivateAbilityParams{XValue: 0}); err == nil {
		t.Fatal("activated with X = 0")
	}
	if err := oldB891Activate(g, me, lamp, game.ActivateAbilityParams{XValue: 3}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	size := me.Library.Size()
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Hand.Size() != hand {
		t.Fatal("the replaced draw put a card in hand before the pick")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, b)
	if !oldB891InHand(me, b) {
		t.Fatal("the kept card was not drawn")
	}
	if oldB891InHand(me, a) || oldB891InHand(me, c) {
		t.Error("a card that was put on the bottom was drawn")
	}
	if got := me.Library.Size(); got != size-1 {
		t.Errorf("library %d, want %d: one card drawn", got, size-1)
	}
	// The two others sit at the bottom of the library.
	cards := me.Library.Cards
	tail := map[uuid.UUID]bool{cards[0].InstanceID: true, cards[1].InstanceID: true}
	if !tail[a] || !tail[c] {
		t.Error("the two cards not kept are not at the bottom of the library")
	}
	// The replacement is spent: the next draw is ordinary.
	next := me.Library.Cards[len(me.Library.Cards)-1].InstanceID
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("second draw: %v", err)
	}
	if !oldB891InHand(me, next) {
		t.Error("a second draw this turn was replaced again")
	}
}

func TestOldB891LampWithXOfOneDrawsTheTopCardWithoutAsking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	lamp := effectstest.PushCatalogPermanent(g, me.ID, "Aladdin's Lamp", "Artifact", oldB891Lamp, false)
	effectstest.FloatMana(t, g, me, "{C}")
	if err := oldB891Activate(g, me, lamp, game.ActivateAbilityParams{XValue: 1}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// X = 1 looks at one card: no question, that card is drawn.
	top := me.Library.Cards[len(me.Library.Cards)-1].InstanceID
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if !oldB891InHand(me, top) {
		t.Error("with one card looked at, it was not drawn")
	}
}

func TestOldB891RingOfMarufPutsAnOutsideCardInHandInsteadOfDrawing(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, effectstest.OutsideCard("Black Lotus", "Artifact"), effectstest.OutsideCard("Mox Pearl", "Artifact"))
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ring := effectstest.PushCatalogPermanent(g, me.ID, "Ring of Ma'rûf", "Artifact", oldB891Maruf, false)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	if err := oldB891Activate(g, me, ring, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ring) {
		t.Error("the Ring is still on the battlefield: exiling it is a cost")
	}
	libSize, handSize := me.Library.Size(), me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no pick over the cards outside the game")
	}
	var lotus uuid.UUID
	for _, id := range pick.ChooseCards {
		if c, ok := g.LookupOutsideCardForEffect(id); ok && c.Name == "Black Lotus" {
			lotus = id
		}
	}
	if lotus == uuid.Nil {
		t.Fatal("Black Lotus was not offered")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, lotus)
	if me.Library.Size() != libSize {
		t.Errorf("library %d -> %d: a card was drawn", libSize, me.Library.Size())
	}
	if me.Hand.Size() != handSize+1 {
		t.Errorf("hand %d -> %d, want one more card", handSize, me.Hand.Size())
	}
	got := false
	for _, c := range me.Hand.Cards {
		got = got || c.Name == "Black Lotus"
	}
	if !got {
		t.Error("Black Lotus is not in hand")
	}
	// The replacement is spent.
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("second draw: %v", err)
	}
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("a second draw this turn was replaced again")
	}
}
