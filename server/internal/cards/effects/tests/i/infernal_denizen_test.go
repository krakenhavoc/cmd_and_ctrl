package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const infernalDenizenOracle = "2f33aced-c737-4b3c-ba25-aff7b340c2d7"

func TestInfernalDenizenIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(infernalDenizenOracle)
	if !ok {
		t.Fatal("Infernal Denizen is not registered")
	}
	if spec.Name != "Infernal Denizen" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

type denizenScene struct {
	g       *game.Game
	me      *game.Player
	denizen uuid.UUID
	bear    uuid.UUID
	swamps  []uuid.UUID
}

func newDenizenScene(t *testing.T, swamps int) denizenScene {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	s := denizenScene{g: g, me: me}
	s.denizen = effectstest.B12Push(g, me.ID, "Infernal Denizen", "Creature — Demon", infernalDenizenOracle, 5, 7)
	s.bear = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < swamps; i++ {
		s.swamps = append(s.swamps, effectstest.B12Push(g, me.ID, "Swamp", "Basic Land — Swamp", "", 0, 0))
	}
	return s
}

func denizenController(g *game.Game, id uuid.UUID) uuid.UUID {
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		return uuid.Nil
	}
	return c.Controller
}

// Two Swamps: the cost is paid (CR 118.12) and nothing else happens.
func TestInfernalDenizenSacrificesTwoSwamps(t *testing.T) {
	s := newDenizenScene(t, 2)
	effectstest.BeginUpkeep(t, s.g, s.me.ID)
	effectstest.AnswerSacrifice(t, s.g, s.me.ID, s.swamps[0])
	effectstest.AnswerSacrifice(t, s.g, s.me.ID, s.swamps[1])
	effectstest.PassPriorityAroundTable(t, s.g)
	for _, id := range s.swamps {
		if s.g.Battlefield.Contains(id) {
			t.Error("a Swamp was not sacrificed")
		}
	}
	if effectstest.IsTapped(s.g, s.denizen) {
		t.Error("the Denizen was tapped although the Swamps were sacrificed")
	}
	if c := effectstest.LatestOptionPickFor(s.g, s.me.ID); c != nil {
		t.Error("an opponent was asked for although the Swamps were sacrificed")
	}
}

// One Swamp: CR 118.3, a cost can't be paid without the resources to pay it
// fully, so the Swamp stays and "if you can't" happens: the Denizen is tapped,
// its controller chooses an opponent, and that opponent takes a creature of
// their choice for as long as the Denizen remains on the battlefield
// (CR 611.2b).
func TestInfernalDenizenWithOneSwampHandsACreatureToTheChosenOpponent(t *testing.T) {
	s := newDenizenScene(t, 1)
	opp := s.g.Seats[2]
	effectstest.BeginUpkeep(t, s.g, s.me.ID)
	if !s.g.Battlefield.Contains(s.swamps[0]) {
		t.Fatal("the only Swamp was sacrificed: a cost of two can't be paid with one")
	}
	if !effectstest.IsTapped(s.g, s.denizen) {
		t.Error("the Denizen was not tapped")
	}
	effectstest.AnswerChoosePlayer(t, s.g, s.me.ID, opp)
	if n := effectstest.AnswerPermanentPicks(t, s.g, opp.ID, map[uuid.UUID][]uuid.UUID{s.me.ID: {s.bear}}); n != 1 {
		t.Fatalf("the chosen opponent was asked %d times, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, s.g)
	if got := denizenController(s.g, s.bear); got != opp.ID {
		t.Fatalf("the Bear is controlled by %v, want the chosen opponent", got)
	}
	s.g.WithWriteLock(func() {
		if err := s.g.DestroyPermanentForEffect(s.denizen); err != nil {
			t.Fatal(err)
		}
	})
	s.g.RunStateChecksForTest()
	if got := denizenController(s.g, s.bear); got != s.me.ID {
		t.Errorf("the Bear is controlled by %v after the Denizen left, want its owner", got)
	}
}

// "may": the chosen opponent can take nothing.
func TestInfernalDenizenOpponentMayDecline(t *testing.T) {
	s := newDenizenScene(t, 0)
	opp := s.g.Seats[1]
	effectstest.BeginUpkeep(t, s.g, s.me.ID)
	effectstest.AnswerChoosePlayer(t, s.g, s.me.ID, opp)
	effectstest.AnswerPermanentPicks(t, s.g, opp.ID, map[uuid.UUID][]uuid.UUID{})
	effectstest.PassPriorityAroundTable(t, s.g)
	if denizenController(s.g, s.bear) != s.me.ID || denizenController(s.g, s.denizen) != s.me.ID {
		t.Error("a creature changed control although the opponent declined")
	}
	if !effectstest.IsTapped(s.g, s.denizen) {
		t.Error("the Denizen was not tapped")
	}
}

// Only an opponent can be chosen (the pool is the controller's opponents).
func TestInfernalDenizenOffersOnlyOpponents(t *testing.T) {
	s := newDenizenScene(t, 0)
	effectstest.BeginUpkeep(t, s.g, s.me.ID)
	c := effectstest.LatestOptionPickFor(s.g, s.me.ID)
	if c == nil {
		t.Fatal("no opponent prompt")
	}
	if len(c.PickOptions) != 3 {
		t.Errorf("%d players offered, want the 3 opponents", len(c.PickOptions))
	}
	for _, o := range c.PickOptions {
		if o.Player == s.me.ID {
			t.Error("the controller was offered as an opponent")
		}
	}
}

// {T}: gain control of target creature for as long as the Denizen remains.
func TestInfernalDenizenTapStealsWhileItRemains(t *testing.T) {
	s := newDenizenScene(t, 0)
	opp := s.g.Seats[1]
	theirs := effectstest.B12Creature(s.g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.B16Activate(t, s.g, s.me.ID, s.denizen, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}},
	})
	effectstest.PassPriorityAroundTable(t, s.g)
	if denizenController(s.g, theirs) != s.me.ID {
		t.Fatal("the target was not taken")
	}
	if err := s.g.ActivateCatalogAbility(s.me.ID, s.denizen, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: s.bear}},
	}); err == nil {
		t.Error("activated while tapped")
	}
	s.g.WithWriteLock(func() {
		if err := s.g.DestroyPermanentForEffect(s.denizen); err != nil {
			t.Fatal(err)
		}
	})
	s.g.RunStateChecksForTest()
	if denizenController(s.g, theirs) != opp.ID {
		t.Error("the creature did not return when the Denizen left")
	}
}
