package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s7_02_test.go — the playtest and Secret Lair planes of GAP7
// batches f197–f200 (seam S7-02, #6479), on the real Planechase table.

var (
	s702Fblthp    = effectstest.PlaneFixture{Oracle: "ec2f6e72-8a2b-44f0-8241-7fe29c601d96", Name: "Fblthp: Completely, Utterly, Totally Lost", TypeLine: "Plane — Secret Lair"}
	s702Squirrels = effectstest.PlaneFixture{Oracle: "7aac9628-f112-4840-91b4-7bb5cd896685", Name: "We Hope You Like Squirrels", TypeLine: "Plane — Secret Lair"}
	s702Phoenix   = effectstest.PlaneFixture{Oracle: "208c0d17-de21-4441-bdf0-0c4554db02c7", Name: "Phoenix Nest", TypeLine: "Plane — Atlanta"}
)

func TestS702PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s702Fblthp, s702Squirrels, s702Phoenix)
}

func s702Tokens(g *game.Game, owner uuid.UUID, name string) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.IsToken() && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

func TestS702FblthpMakesAMapOnPlaneswalkAndUpkeepAndLootsOnChaos(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s702Fblthp)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, s702Fblthp.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Map")); n != 1 {
		t.Fatalf("%d Map tokens after the planeswalk, want 1", n)
	}
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(land) })
	before := me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardOwed(g, me.ID) != 2 {
		t.Fatalf("chaos queued a %d-card discard, want 2", effectstest.DiscardOwed(g, me.ID))
	}
	effectstest.DiscardFromHand(t, g, me.ID)
	var untap *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == me.ID && effectstest.HasID(c.ChooseCards, land) {
			untap = c
		}
	}
	if untap == nil {
		t.Fatal("no untap prompt after the discard")
	}
	if err := g.ResolveChooseCards(untap.ID, me.ID, []uuid.UUID{land}); err != nil {
		t.Fatalf("ResolveChooseCards(untap): %v", err)
	}
	if got := me.Hand.Size(); got != before {
		t.Errorf("hand %d after draw two, discard two, want %d", got, before)
	}
	if c, _ := g.LookupCardForEffect(land); c.Tapped {
		t.Error("the chosen land was not untapped")
	}
}

func TestS702SquirrelsForEachUpkeepAndEachCasterAndCountersOnChaos(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s702Squirrels)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Test Ritual", "Sorcery", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Squirrel")); n != 1 {
		t.Fatalf("%d Squirrels for the caster, want 1", n)
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	sq := s702Tokens(g, me.ID, "Squirrel")[0]
	if c := effectstest.LayeredCard(t, g, sq.InstanceID); c.CurrentPower() != 2 {
		t.Errorf("the Squirrel is %d/%d after chaos, want 2/2", c.CurrentPower(), c.CurrentToughness())
	}
	// The next player's upkeep gives that player a Squirrel.
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToUpkeepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, next.ID, "Squirrel")); n != 1 {
		t.Errorf("%d Squirrels for the upkeep's player, want 1", n)
	}
}

func TestS702PhoenixNestBurnsTheGroundAndReturnsFlyers(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s702Phoenix)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ground := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	bird := effectstest.B12Creature(g, opp.ID, "Bird", "Creature — Bird", 1, 1)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(opp.ID, bird, game.CounterFlying, 1) })
	planeswalkToPlane(t, g, s702Phoenix.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if effects.OnBattlefield(g, ground) {
		t.Error("a creature without flying survived 4 damage")
	}
	if !effects.OnBattlefield(g, bird) {
		t.Error("a flyer was dealt damage")
	}

	dead := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	rollChaos(t, g, me.ID)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, effectstest.CardRefs(dead)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, dead) {
		t.Fatal("the creature card did not return")
	}
	c := effectstest.LayeredCard(t, g, dead)
	if c.Counters[game.CounterFlying] != 1 || !effectstest.HasEffectiveKeyword(t, g, dead, "flying") {
		t.Errorf("the returned creature has counters %v", c.Counters)
	}
	if !effectstest.HasEffectiveKeyword(t, g, dead, "haste") || !effectstest.HasEffectiveKeyword(t, g, dead, "lifelink") {
		t.Errorf("the returned flyer: haste %v lifelink %v", effectstest.HasEffectiveKeyword(t, g, dead, "haste"), effectstest.HasEffectiveKeyword(t, g, dead, "lifelink"))
	}
	if effectstest.HasEffectiveKeyword(t, g, bird, "lifelink") {
		t.Error("an opponent's flyer has lifelink")
	}
}
