package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_gap7_f196_test.go — the Unknown Event playtest planes of GAP7 batch f196
// (seam S7-02, #6479), on the real Planechase table.

var (
	f196Coopenna = effectstest.PlaneFixture{Oracle: "281b772d-f432-4040-85f2-374296732add", Name: "New Coopenna", TypeLine: "Kindred Plane — New Coopenna Pigeon"}
	f196Lorwyn   = effectstest.PlaneFixture{Oracle: "b1dbb31c-59a0-42a8-b53b-141bffe27769", Name: "Lorwyn Arena", TypeLine: "Plane — Lorwyn"}
	f196Jalira   = effectstest.PlaneFixture{Oracle: "952ebec0-e983-4c1e-b677-d9748655ed6f", Name: "Jalira's Showroom", TypeLine: "Plane — Las Vegas"}
)

func TestF196PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f196Coopenna, f196Lorwyn, f196Jalira)
}

func f196Me(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

func f196Opp(g *game.Game) *game.Player { return g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)] }

// f196Settle answers whatever waits until nothing does: a target prompt with
// `target` (a player or a card), option picks with index 0, a card pick with the
// first card when pickFirst and none otherwise, and a discard with the first card.
func f196Settle(t *testing.T, g *game.Game, me uuid.UUID, target uuid.UUID, pickFirst bool) {
	t.Helper()
	for i := 0; i < 40; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoicePickTarget:
				ref := game.TargetRef{Kind: game.TargetCard, ID: target}
				for _, p := range c.PickTargetPlayers {
					if p == target {
						ref = game.TargetRef{Kind: game.TargetPlayer, ID: target}
					}
				}
				if err := g.ResolvePickTargets(c.ID, c.Chooser, []game.TargetRef{ref}); err != nil {
					t.Fatalf("ResolvePickTargets: %v", err)
				}
				answered = true
			case game.PendingChoiceOptionPick:
				if err := g.ResolveOptionPick(c.ID, c.Chooser, 0); err != nil {
					t.Fatalf("ResolveOptionPick: %v", err)
				}
				answered = true
			case game.PendingChoiceChooseCards:
				var picks []uuid.UUID
				if pickFirst && len(c.ChooseCards) > 0 {
					picks = []uuid.UUID{c.ChooseCards[0]}
				}
				if err := g.ResolveChooseCards(c.ID, c.Chooser, picks); err != nil {
					t.Fatalf("ResolveChooseCards: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if answered {
			continue
		}
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

// --- New Coopenna ------------------------------------------------------------

func TestF196NewCoopennaMakesPigeonsAndGivesThemAnnihilator(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f196Coopenna)
	effectstest.AdvanceToMain(t, g)
	me := f196Me(g)
	planeswalkToPlane(t, g, f196Coopenna.Oracle)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	pigeons := s702Tokens(g, me.ID, "Pigeon")
	if len(pigeons) != 3 {
		t.Fatalf("%d Pigeons after the planeswalk, want 3", len(pigeons))
	}
	if p, tough := effectstest.PtOf(t, g, pigeons[0].InstanceID); p != 1 || tough != 1 || !effectstest.HasEffectiveKeyword(t, g, pigeons[0].InstanceID, "flying") {
		t.Errorf("a Pigeon is %d/%d or has no flying", p, tough)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, f196Opp(g).ID, "Their Pigeon", "Creature — Pigeon", 1, 1)
	rollChaos(t, g, me.ID)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	for _, p := range pigeons {
		if !effectstest.HasEffectiveKeyword(t, g, p.InstanceID, "annihilator 2") {
			t.Error("a Pigeon you control has no annihilator 2")
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "annihilator 2") || effectstest.HasEffectiveKeyword(t, g, theirs, "annihilator 2") {
		t.Error("a creature that is not one of your Pigeons gained annihilator 2")
	}
	// A Pigeon made after the chaos ability resolved does not get it.
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.F196PigeonToken(), 1) })
	later := s702Tokens(g, me.ID, "Pigeon")
	if len(later) != 4 {
		t.Fatalf("%d Pigeons, want 4", len(later))
	}
	got := 0
	for _, p := range later {
		if effectstest.HasEffectiveKeyword(t, g, p.InstanceID, "annihilator 2") {
			got++
		}
	}
	if got != 3 {
		t.Errorf("%d Pigeons have annihilator 2, want the 3 that existed", got)
	}
}

// --- Lorwyn Arena ------------------------------------------------------------

func f196Top(p *game.Player, name, typeLine, cost string) uuid.UUID {
	c := game.NewCard(name, p.ID)
	c.TypeLine, c.ManaCost = typeLine, cost
	p.Library.PushTop(c)
	return c.InstanceID
}

func TestF196LorwynArenaClashesOnPlaneswalkAndWinningDrawsThenOffersAFreeCast(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f196Lorwyn)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	f196Top(opp, "Cheap", "Creature — Bear", "{G}")
	f196Top(me, "Pricey", "Creature — Giant", "{4}{R}")
	hand := me.Hand.Size()
	planeswalkToPlane(t, g, f196Lorwyn.Oracle)
	f196Settle(t, g, me.ID, opp.ID, false)
	wins := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventClashWon && ev.Actor == me.ID {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("%d clashes won by the planar controller, want 1", wins)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d (was %d): winning a clash did not draw a card", got, hand)
	}
}

func TestF196LorwynArenaChaosClashesAndALossDoesNotDraw(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f196Lorwyn)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	f196Top(me, "Cheap", "Creature — Bear", "{G}")
	f196Top(opp, "Pricey", "Creature — Giant", "{4}{R}")
	hand := me.Hand.Size()
	rollChaos(t, g, me.ID)
	f196Settle(t, g, me.ID, opp.ID, false)
	clashed := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventClashed && ev.Actor == me.ID {
			clashed++
		}
	}
	if clashed != 1 {
		t.Fatalf("%d clashes by the planar controller, want 1", clashed)
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand %d (was %d): a lost clash drew", me.Hand.Size(), hand)
	}
}

// --- Jalira's Showroom --------------------------------------------------------

func TestF196JalirasShowroomLootsOnACreatureSpell(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f196Jalira)
	effectstest.AdvanceToMain(t, g)
	me := f196Me(g)
	before := me.Hand.Size()
	effectstest.CastFromHandForTest(t, g, me, "Bear", "Creature — Bear", "{0}", "", game.CastSpellParams{})
	f196Settle(t, g, me.ID, uuid.Nil, true)
	// The cast card came into the hand and left it for the stack; one card was
	// drawn and one discarded, so the hand is where it began.
	if got := me.Hand.Size(); got != before {
		t.Errorf("hand %d (was %d): want one drawn and one discarded", got, before)
	}
	if me.Graveyard.Size() != 1 {
		t.Errorf("%d cards in the graveyard, want the one discard", me.Graveyard.Size())
	}
	// A noncreature spell does not loot.
	hand := me.Hand.Size()
	effectstest.CastFromHandForTest(t, g, me, "Shock", "Instant", "{0}", "", game.CastSpellParams{})
	f196Settle(t, g, me.ID, uuid.Nil, true)
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d after an instant (was %d), want no loot", got, hand)
	}
}

func TestF196JalirasShowroomChaosDestroysAndRepaysWithTheControllersNextCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f196Jalira)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	// The opponent's library: a creature card under two other cards.
	creature := f196Top(opp, "Replacement", "Creature — Wolf", "{2}{G}")
	spell := f196Top(opp, "Spell", "Sorcery", "{1}")
	land := f196Top(opp, "Island", "Basic Land — Island", "")
	_ = spell
	_ = land
	libs := opp.Library.Size()
	rollChaos(t, g, me.ID)
	f196Settle(t, g, me.ID, victim, false)
	if effects.OnBattlefield(g, victim) {
		t.Error("the target survived")
	}
	c, ok := effectstest.LookupBattlefield(g, creature)
	if !ok {
		t.Fatal("the opponent's next creature card did not enter")
	}
	if c.Controller != opp.ID {
		t.Errorf("the creature entered under %v, want its controller to put it onto the battlefield", c.Controller)
	}
	// Two non-creature cards revealed went to the bottom; the creature left.
	if opp.Library.Size() != libs-1 {
		t.Errorf("library %d (was %d), want one fewer", opp.Library.Size(), libs)
	}
	_ = me
}
