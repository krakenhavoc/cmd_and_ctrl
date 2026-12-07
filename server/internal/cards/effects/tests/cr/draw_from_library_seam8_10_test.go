package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// draw_from_library_seam8_10_test.go — seam S8-10 (#6479): cards that draw
// a card from another player's library.

const (
	s810Centrifuge = "c0ef6700-0fd2-4a22-b2c2-2dd91d6fc6d5"
	s810SpyEye     = "0b4b9a83-e1bc-446b-9293-0618bb2696cf"
	s810VCC        = "5063f840-0aed-4e2d-98d8-65b39e95e3c9"
)

func TestS810CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{s810Centrifuge: "Centrifuge", s810SpyEye: "Spy Eye", s810VCC: "Very Cryptic Command"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec.Completeness)
		}
	}
}

// s810Top is p's top library card.
func s810Top(t *testing.T, p *game.Player) uuid.UUID {
	t.Helper()
	c, err := p.Library.Top()
	if err != nil {
		t.Fatalf("%s's library: %v", p.Name, err)
	}
	return c.InstanceID
}

func TestSpyEyeMayDrawFromTheDamagedPlayersLibrary(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		spy := effectstest.PushCatalogPermanent(g, me.ID, "Spy Eye", "Creature — Eye Spy", s810SpyEye, false)
		top := s810Top(t, opp)
		myTop := s810Top(t, me)
		effectstest.AttackWith(t, g, opp.ID, spy)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Contains(top); got != yes {
			t.Errorf("yes=%v: the damaged player's top card in the controller's hand = %v", yes, got)
		}
		if opp.Library.Contains(top) == yes {
			t.Errorf("yes=%v: the card is still in the damaged player's library = %v", yes, opp.Library.Contains(top))
		}
		if me.Hand.Contains(myTop) || !me.Library.Contains(myTop) {
			t.Errorf("yes=%v: the controller drew from their own library", yes)
		}
	}
}

func TestVeryCrypticCommandDrawsFromTheChosenOpponentsLibraryBeforeTheNextMode(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, a, b := g.Seats[0], g.Seats[1], g.Seats[2]
	top, other := s810Top(t, b), s810Top(t, a)
	effectstest.CastCatalogSpellWithModes(t, g, "Very Cryptic Command", "Instant", s810VCC, []int{0, 3})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.OnBattlefieldNamed(g, "Gnome"); n != 0 {
		t.Fatal("the Gnome was made before the opponent was chosen")
	}
	offered := effectstest.OtOfferedSeats(effectstest.OtOptionPick(t, g, me.ID))
	if len(offered) != 3 {
		t.Fatalf("offered %d opponents, want 3", len(offered))
	}
	effectstest.OtChooseOpponent(t, g, me.ID, b.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(top) || b.Library.Contains(top) {
		t.Error("the caster did not draw the chosen opponent's top card")
	}
	if me.Hand.Contains(other) {
		t.Error("the caster drew from an opponent they did not choose")
	}
	if n := effectstest.OnBattlefieldNamed(g, "Gnome"); n != 1 {
		t.Errorf("%d Gnomes, want 1", n)
	}
}

func TestVeryCrypticCommandFrogAndCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Keywords = []string{"flying"}
			}
		}
	})
	g.BumpLayerVersionForTest()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Very Cryptic Command", TypeLine: "Instant", OracleID: s810VCC, Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Modes: []int{2, 3}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 1 || tough != 1 || !c.HasSubtype("Frog") || c.HasSubtype("Bear") || effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Errorf("the creature is %+v, want a 1/1 Frog with no abilities", c)
	}
	if n := effectstest.OnBattlefieldNamed(g, "Gnome"); n != 1 {
		t.Errorf("%d Gnomes, want 1", n)
	}
}

func TestCentrifugeEachPlayerDrawsFromTheLibraryToTheirRightThenTreasures(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	tops := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		tops[p.ID] = s810Top(t, p)
	}
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	effectstest.PushAttraction(g, me.ID, "Centrifuge", s810Centrifuge, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	for _, p := range g.Seats {
		var right uuid.UUID
		g.WithWriteLock(func() { right = g.NearestOpponentForEffect(p.ID, game.AttackDirectionRight) })
		if !p.Hand.Contains(tops[right]) || p.Hand.Size() != hands[p.ID]+1 {
			t.Errorf("%s did not draw the top card of the library to their right", p.Name)
		}
		if p.Hand.Contains(tops[p.ID]) {
			t.Errorf("%s drew their own top card", p.Name)
		}
	}
	if n := effectstest.OnBattlefieldNamed(g, "Treasure"); n != 3 {
		t.Errorf("%d Treasures, want 3", n)
	}
}
