package testss82m

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f018_test.go — Unfinity Attractions and the Gamer (S82 gap7
// batch f018).

const (
	f018StorybookRide  = "53032819-917e-4777-b37f-7cc1ac196940"
	f018SwingingShip   = "65215f0d-d664-44ac-8c27-c4b5a1a01c11"
	f018Gamer          = "dcb9337b-d5fd-4cd2-a41f-900d170a5ded"
	f018TrashBin       = "f104a6a2-1d98-48c7-90f8-eed94eab0ca0"
	f018TunnelOfLove   = "e6dd25bd-8017-4691-86ba-466c68d9fd8a"
	f018FillerAttract  = ""
	f018GamerTypeLine  = "Legendary Creature — Human Gamer Guest"
	f018AttractionName = "Filler Attraction"
)

func TestF018CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f018StorybookRide: "Storybook Ride", f018SwingingShip: "Swinging Ship", f018Gamer: "The Most Dangerous Gamer",
		f018TrashBin: "Trash Bin", f018TunnelOfLove: "Tunnel of Love",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %q %s", name, ok, spec.Name, spec.Completeness)
		}
	}
}

// f018Deck gives the seat an Attraction deck of n filler cards.
func f018Deck(g *game.Game, p *game.Player, n int) []game.Card {
	cards := make([]game.Card, n)
	for i := range cards {
		cards[i] = effectstest.AttractionCard(p.ID, f018AttractionName, "", 1)
	}
	g.WithWriteLock(func() {
		p.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: p.ID}
		for _, c := range cards {
			p.AttractionDeck.PushTop(c)
		}
	})
	return cards
}

func TestF018GamerOpensOnEntryAndGrowsPerOpen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	deck := f018Deck(g, me, 3)
	gamer := effectstest.CastAndResolveCreature(t, g, "The Most Dangerous Gamer", f018GamerTypeLine, f018Gamer)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, deck[2].InstanceID) == nil {
		t.Fatal("entering did not open an Attraction")
	}
	c := effectstest.FindBattlefieldCardForTest(g, gamer)
	if c == nil || c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("one open puts one +1/+1 counter on the Gamer: %+v", c)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, gamer, "deathtouch") {
		t.Error("no deathtouch")
	}
}

func TestF018GamerOpensWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	deck := f018Deck(g, me, 3)
	gamer := effectstest.B12Push(g, me.ID, "The Most Dangerous Gamer", f018GamerTypeLine, f018Gamer, 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, gamer)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, deck[2].InstanceID) == nil {
		t.Error("attacking did not open an Attraction")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, gamer); c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("one open, %d counters", c.Counters[game.CounterPlusOne])
	}
}

func TestF018GamerDoesNotCountAnOpponentsOpen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gamer := effectstest.B12Push(g, me.ID, "The Most Dangerous Gamer", f018GamerTypeLine, f018Gamer, 2, 2)
	f018Deck(g, opp, 2)
	g.WithWriteLock(func() { _ = g.OpenAttractionsForEffect(opp.ID, uuid.Nil, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, gamer); c.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("an opponent's open put %d counters on the Gamer", c.Counters[game.CounterPlusOne])
	}
}

func TestF018GamerDestroysAPermanentWhenYouClaimAPrize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Most Dangerous Gamer", f018GamerTypeLine, f018Gamer, 2, 2)
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 3, 3)
	g.WithWriteLock(func() { g.ClaimPrizeForEffect(me.ID, uuid.New()) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if effectstest.FindBattlefieldCardForTest(g, victim) != nil {
		t.Error("the targeted permanent was not destroyed")
	}
}

func TestF018GamerIgnoresAnOpponentsPrize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Most Dangerous Gamer", f018GamerTypeLine, f018Gamer, 2, 2)
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 3, 3)
	g.WithWriteLock(func() { g.ClaimPrizeForEffect(opp.ID, uuid.New()) })
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil || effectstest.FindBattlefieldCardForTest(g, victim) == nil {
		t.Error("an opponent's prize triggered the Gamer")
	}
}

func TestF018TrashBinMillsTwoThenReturnsOneAtRandom(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	f018Library(g, me, 1, 2, 3, 4)
	effectstest.PushAttraction(g, me.ID, "Trash Bin", f018TrashBin, effectstest.EveryNumber...)
	hand, lib := me.Hand.Size(), me.Library.Size()
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if me.Library.Size() != lib-2 {
		t.Errorf("library %d, want %d: two cards milled", me.Library.Size(), lib-2)
	}
	if me.Hand.Size() != hand+1 || me.Graveyard.Size() != 1 {
		t.Errorf("hand %d (want %d), graveyard %d (want 1): one of the two returned", me.Hand.Size(), hand+1, me.Graveyard.Size())
	}
}

func TestF018TrashBinWithAnEmptyLibraryReturnsNothing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	f018Library(g, me)
	effectstest.PushAttraction(g, me.ID, "Trash Bin", f018TrashBin, effectstest.EveryNumber...)
	hand := me.Hand.Size()
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand)
	}
}

func f018PhasesAhead(g *game.Game) []int {
	var out []int
	g.ReadSnapshot(func() {
		for _, p := range g.UpcomingStepsForEffect() {
			if len(out) == 0 || out[len(out)-1] != p.PhaseID {
				out = append(out, p.PhaseID)
			}
		}
	})
	return out
}

func TestF018SwingingShipAddsACombatAfterTheFirst(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushAttraction(g, me.ID, "Swinging Ship", f018SwingingShip, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	// combat, the added combat, the second main phase, the ending phase.
	if got, want := f018PhasesAhead(g), []int{3, 6, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("phases ahead %v, want %v", got, want)
	}
	bound := 0
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.OnPhaseID == 6 && dt.At == game.StepBeginCombat {
			bound++
		}
	}
	if bound != 1 {
		t.Errorf("%d untap triggers bound to the added combat, want 1", bound)
	}
}

func TestF018SwingingShipAfterTheFirstCombatAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PushAttraction(g, me.ID, "Swinging Ship", f018SwingingShip, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if got, want := f018PhasesAhead(g), []int{5}; !reflect.DeepEqual(got, want) {
		t.Errorf("phases ahead %v, want %v: no combat is added once the first has ended", got, want)
	}
}

func TestF018SwingingShipUntapsAttackersAtTheAddedCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushAttraction(g, me.ID, "Swinging Ship", f018SwingingShip, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("the attacker did not tap")
	}
	for i := 0; i < 60 && !(g.Turn.Step == game.StepBeginCombat && g.Turn.PhaseID == 6); i++ {
		effectstest.StepOnce(t, g)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, bear) {
		t.Error("the creature that attacked was not untapped at the beginning of the added combat")
	}
}

func f018Exiled(g *game.Game, p *game.Player) []uuid.UUID {
	var ids []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Owner == p.ID {
				ids = append(ids, c.InstanceID)
			}
		}
	})
	return ids
}

func TestF018StorybookRideExilesOneCardPerAttractionVisited(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	lib := f018Library(g, me, 1, 2, 3, 4, 5)
	effectstest.PushAttraction(g, me.ID, "Storybook Ride", f018StorybookRide, effectstest.EveryNumber...)
	effectstest.PushAttraction(g, me.ID, f018AttractionName, "", effectstest.EveryNumber...)
	effectstest.PushAttraction(g, me.ID, f018AttractionName, "", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	got := f018Exiled(g, me)
	if len(got) != 3 {
		t.Fatalf("%d cards exiled, want 3 (three Attractions visited, this one included)", len(got))
	}
	for _, id := range lib[:3] {
		if !effectstest.HasID(got, id) {
			t.Errorf("the top three cards were not the ones exiled: missing %v", id)
		}
	}
}

func TestF018StorybookRideBottomsWhatIsStillExiledAtTheEndStep(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	lib := f018Library(g, me, 1, 2, 3, 4, 5)
	effectstest.PushAttraction(g, me.ID, "Storybook Ride", f018StorybookRide, effectstest.EveryNumber...)
	effectstest.PushAttraction(g, me.ID, f018AttractionName, "", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if got := f018Exiled(g, me); len(got) != 2 {
		t.Fatalf("%d cards exiled, want 2", len(got))
	}
	// One of them is played (here: moved to the hand); it is not put back.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, lib[0]); err != nil {
		t.Fatalf("move: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePutInLibrary {
			if err := g.ResolvePutInLibrary(c.ID, me.ID, append([]uuid.UUID(nil), c.ScryCards...), nil); err != nil {
				t.Fatalf("order: %v", err)
			}
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := f018Exiled(g, me); len(got) != 0 {
		t.Errorf("cards still exiled: %v", got)
	}
	if !me.Hand.Contains(lib[0]) {
		t.Error("the card that was played went back")
	}
	if n := me.Library.Size(); n != 4 {
		t.Fatalf("library %d, want 4 (3 left + 1 put back)", n)
	}
	if bottom := me.Library.Cards[0].InstanceID; bottom != lib[1] {
		t.Errorf("the unplayed card is not on the bottom of the library")
	}
}

func f018Duel(t *testing.T) (g *game.Game, me, opp *game.Player, mine, theirs uuid.UUID) {
	t.Helper()
	g = effectstest.InMainPhase(t)
	me, opp = g.Seats[0], g.Seats[1]
	mine = effectstest.PushVanillaCreature(g, me.ID, "My Bear", 3, 3)
	theirs = effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.PushAttraction(g, me.ID, "Tunnel of Love", f018TunnelOfLove, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.AnswerChooseCards(t, g, opp.ID, theirs)
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	return
}

func TestF018TunnelOfLoveExilesBothAndReturnsThemAtTheEndStep(t *testing.T) {
	g, me, opp, mine, theirs := f018Duel(t)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, mine) != nil || effectstest.FindBattlefieldCardForTest(g, theirs) != nil {
		t.Fatal("the chosen creatures are not exiled")
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.GtSettle(t, g)
	// A returned card is a new object (CR 400.7), so look for it by name.
	for name, owner := range map[string]*game.Player{"My Bear": me, "Their Bear": opp} {
		found := false
		g.ReadSnapshot(func() {
			for _, c := range g.Battlefield.Cards {
				if c.Name == name && c.Controller == owner.ID {
					found = true
				}
			}
		})
		if !found {
			t.Errorf("%s did not return under its owner's control at the beginning of the end step", name)
		}
	}
}

func TestF018TunnelOfLoveMakesThemFightIfYouDecline(t *testing.T) {
	g, me, _, mine, theirs := f018Duel(t)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if effectstest.FindBattlefieldCardForTest(g, theirs) != nil {
		t.Error("their 2/2 survived a fight with a 3/3")
	}
	c := effectstest.FindBattlefieldCardForTest(g, mine)
	if c == nil || c.DamageMarked != 2 {
		t.Errorf("my creature should be on the battlefield with 2 damage: %+v", c)
	}
}

func TestF018TunnelOfLoveWithNoCreatureOfTheirsStillWorksOnYours(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 3, 3)
	effectstest.PushAttraction(g, me.ID, "Tunnel of Love", f018TunnelOfLove, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, mine) != nil {
		t.Fatal("my creature is not exiled")
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.GtSettle(t, g)
	back := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "My Bear" && c.Controller == me.ID {
				back = true
			}
		}
	})
	if !back {
		t.Error("my creature did not return")
	}
}

// f018Library gives `p` a library of cards with the given mana values,
// the first of them on top.
func f018Library(g *game.Game, p *game.Player, values ...int) []uuid.UUID {
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		p.Library = &game.Zone{Kind: game.ZoneLibrary, Owner: p.ID}
		for i := len(values) - 1; i >= 0; i-- {
			c := game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID}
			if values[i] > 0 {
				c.ManaCost = "{" + string(rune('0'+values[i])) + "}"
			}
			p.Library.PushTop(c)
		}
		for i := len(p.Library.Cards) - 1; i >= 0; i-- {
			ids = append(ids, p.Library.Cards[i].InstanceID)
		}
	})
	return ids
}
