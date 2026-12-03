package testsa

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// attractions_f015_test.go — Unfinity Attractions and Employees, gap batch f015
// (#6479, S82). Each test drives the printed event through the engine.

const (
	f015PassHolder     = "7bf6f13a-3c90-4bda-bc84-e026828bf4d1"
	f015Incident       = "bcf5a931-6ce8-4721-98ab-8bd295f26a13"
	f015BalloonStand   = "abb6f51b-2a14-44ac-8c19-e135c9deb1ea"
	f015BlackHole      = "25783439-9b22-4882-a7c2-e0b1fc2f7ec6"
	f015BounceChamber  = "b0b9d116-6776-40eb-8191-50fa570419eb"
	f015BumperCars     = "f2fe3d93-77f0-400f-85f1-dc6e84111bff"
	f015ClownExtruder  = "71da6074-227a-4561-be1f-13477266f2be"
	f015ComplaintsClrk = "018627e1-ba32-4452-b3d1-6c2a39759aff"
	f015DeeKay         = "e4a338d5-8cd5-4583-893b-ebbede2280c6"
)

func TestF015CardsAreRegisteredFull(t *testing.T) {
	for _, id := range []string{f015PassHolder, f015Incident, f015BalloonStand, f015BlackHole, f015BounceChamber, f015BumperCars, f015ClownExtruder, f015ComplaintsClrk, f015DeeKay} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f015Roll has `who` roll a die that shows `result` (a d6).
func f015Roll(g *game.Game, who uuid.UUID, result int) {
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: who, Sides: 6, Amount: result})
	})
	g.RunStateChecksForTest()
}

func TestF015ClownExtruderVisitMakesAClownRobot(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushAttraction(g, me.ID, "Clown Extruder", f015ClownExtruder, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Clown Robot" && c.Power == 1 && c.Toughness == 1 && c.HasColor("W") && c.IsToken() {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d white 1/1 Clown Robot tokens, want 1", n)
	}
}

func TestF015ComplaintsClerkOpensAnAttractionAndMakesClownsOnAOne(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	deck := fillerAttractions(me.ID, 2)
	giveAttractionDeck(g, me, deck...)
	before := len(g.Events)
	effectstest.CastAndResolveCreature(t, g, "Complaints Clerk", "Creature — Sloth Beast Employee", f015ComplaintsClrk)
	effectstest.PassPriorityAroundTable(t, g)
	if opened := attractionsOpened(g, me.ID, before); len(opened) != 1 {
		t.Fatalf("opened %v, want one Attraction", opened)
	}
	for _, r := range []int{2, 6} {
		f015Roll(g, me.ID, r)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Clown Robot"); n != 0 {
		t.Fatalf("%d Clown Robots after rolling a 2 and a 6, want 0", n)
	}
	f015Roll(g, g.Seats[1].ID, 1) // an opponent's 1 is not yours
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Clown Robot"); n != 0 {
		t.Fatalf("%d Clown Robots after an opponent rolled a 1, want 0", n)
	}
	f015Roll(g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Clown Robot"); n != 1 {
		t.Errorf("%d Clown Robots after rolling a 1, want 1", n)
	}
}

func TestF015DeeKayRollTriggers(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.CastAndResolveCreature(t, g, "Dee Kay, Finder of the Lost", "Legendary Creature — Zombie Employee", f015DeeKay)
	effectstest.PassPriorityAroundTable(t, g)
	// 2: drain 1 from each opponent.
	myLife, theirLife := me.Life, opp.Life
	f015Roll(g, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife+1 || opp.Life != theirLife-1 {
		t.Errorf("after a 2: life %d and %d, want %d and %d", me.Life, opp.Life, myLife+1, theirLife-1)
	}
	// 6: return a creature card from the graveyard.
	dead := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	f015Roll(g, me.ID, 6)
	effectstest.PickCard(t, g, me.ID, dead)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(dead) {
		t.Error("the creature card was not returned to hand after a 6")
	}
	// 4: tap or untap target artifact or creature, may.
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	f015Roll(g, me.ID, 4)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	opt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, me.ID)
	if opt == nil {
		t.Fatal("no tap-or-untap choice after a 4")
	}
	if err := g.ResolveOptionPick(opt.ID, me.ID, 0); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || !c.Tapped {
		t.Errorf("the target is not tapped: %+v", c)
	}
	// Another number does nothing.
	f015Roll(g, me.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife+1 {
		t.Errorf("a 3 changed life to %d", me.Life)
	}
}

func TestF015BounceChamberReturnsTheLowestToughnessCreatureYouDontControl(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	mine := effectstest.PushVanillaCreature(g, me.ID, "My Mouse", 1, 1)
	big := effectstest.PushVanillaCreature(g, opp.ID, "Big", 5, 5)
	small := effectstest.PushVanillaCreature(g, third.ID, "Small", 2, 2)
	effectstest.PushAttraction(g, me.ID, "Bounce Chamber", f015BounceChamber, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if g.Battlefield.Contains(small) || !third.Hand.Contains(small) {
		t.Error("the lowest-toughness creature was not returned to its owner's hand")
	}
	if !g.Battlefield.Contains(big) || !g.Battlefield.Contains(mine) {
		t.Error("a higher-toughness creature, or your own, was returned")
	}
}

func TestF015BounceChamberAsksWhichOfTheTiedCreaturesToReturn(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.PushVanillaCreature(g, opp.ID, "Twin A", 3, 2)
	b := effectstest.PushVanillaCreature(g, opp.ID, "Twin B", 1, 2)
	effectstest.PushAttraction(g, me.ID, "Bounce Chamber", f015BounceChamber, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, b)
	if !opp.Hand.Contains(b) || !g.Battlefield.Contains(a) {
		t.Error("the chosen tied creature was not the one returned")
	}
}

func TestF015BounceChamberWithNoOpposingCreatureDoesNothing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	mine := effectstest.PushVanillaCreature(g, me.ID, "My Mouse", 1, 1)
	effectstest.PushAttraction(g, me.ID, "Bounce Chamber", f015BounceChamber, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Error("your own creature was returned")
	}
}

func TestF015BumperCarsMakesTheTargetMustBeBlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.ReqCreature(g, me.ID, "Bear", "", 2, 2, "haste")
	wall := effectstest.ReqCreature(g, opp.ID, "Wall", "", 0, 4)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushAttraction(g, me.ID, "Bumper Cars", f015BumperCars, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.FrSettle(t, g, effectstest.FrCard(bear))
	effectstest.ReqToBlockers(t, g, bear)
	br := effectstest.ReqRefusal(t, g.PassPriority())
	if got := br.Sentence(opp.ID); !strings.Contains(got, "must be blocked if able") {
		t.Errorf("refusal %q does not name the requirement", got)
	}
	if err := effectstest.ReqBlock(t, g, bear, wall); err != nil {
		t.Fatal(err)
	}
}

func TestF015BalloonStandModes(t *testing.T) {
	visit := func(t *testing.T, mode int) (*game.Game, *game.Player) {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		effectstest.PushAttraction(g, me.ID, "Balloon Stand", f015BalloonStand, effectstest.EveryNumber...)
		effectstest.RollToVisit(t, g, me.ID)
		return g, me
	}
	t.Run("makes a Balloon", func(t *testing.T) {
		g, me := visit(t, 0)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
		if c == nil {
			t.Fatalf("no mode pick: %+v", g.PendingChoices)
		}
		if err := g.ResolveModePick(c.ID, me.ID, []int{0}); err != nil {
			t.Fatalf("mode: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Balloon" && c.IsToken() && c.Power == 1 && c.HasColor("R") && effectstest.HasKeywordOf(g, c.InstanceID, "flying") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d red flying 1/1 Balloons, want 1", n)
		}
	})
	t.Run("sacrifices a Balloon to give flying", func(t *testing.T) {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		balloon := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Balloon", TypeLine: "Token Creature — Balloon", Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		effectstest.PushAttraction(g, me.ID, "Balloon Stand", f015BalloonStand, effectstest.EveryNumber...)
		effectstest.RollToVisit(t, g, me.ID)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
		if c == nil {
			t.Fatalf("no mode pick: %+v", g.PendingChoices)
		}
		if err := g.ResolveModePick(c.ID, me.ID, []int{1}); err != nil {
			t.Fatalf("mode: %v", err)
		}
		effectstest.PickCard(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {balloon}})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(balloon) {
			t.Error("the Balloon was not sacrificed")
		}
		if !effectstest.HasKeywordOf(g, bear, "flying") {
			t.Error("the target did not gain flying")
		}
	})
	t.Run("with no Balloon to sacrifice, nothing happens", func(t *testing.T) {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		effectstest.PushAttraction(g, me.ID, "Balloon Stand", f015BalloonStand, effectstest.EveryNumber...)
		effectstest.RollToVisit(t, g, me.ID)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
		if err := g.ResolveModePick(c.ID, me.ID, []int{1}); err != nil {
			t.Fatalf("mode: %v", err)
		}
		effectstest.PickCard(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.HasKeywordOf(g, bear, "flying") {
			t.Error("the target gained flying without a sacrifice")
		}
	})
}

func TestF015BlackHoleDestroysTheTargetAndUpToXOthers(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	victims := []uuid.UUID{
		effectstest.PushVanillaCreature(g, opp.ID, "V1", 2, 2),
		effectstest.PushVanillaCreature(g, opp.ID, "V2", 2, 2),
		effectstest.PushVanillaCreature(g, opp.ID, "V3", 2, 2),
	}
	effectstest.PushAttraction(g, me.ID, "Filler One", "", effectstest.EveryNumber...)
	effectstest.PushAttraction(g, me.ID, "Filler Two", "", effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID) // both are visited: X = 2
	effectstest.FrSettle(t, g)
	if n := effects.AttractionsVisitedThisTurnBy(g, me.ID); n != 2 {
		t.Fatalf("%d Attractions visited, want 2", n)
	}
	effectstest.CastCatalogSpell(t, g, "Black Hole", "Sorcery", f015BlackHole, []game.TargetRef{
		{Kind: game.TargetCard, ID: victims[0], Slot: 0},
		{Kind: game.TargetCard, ID: victims[1], Slot: 1},
		{Kind: game.TargetCard, ID: victims[2], Slot: 1},
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, v := range victims {
		if g.Battlefield.Contains(v) {
			t.Errorf("%s survived Black Hole with three targets and X = 2", v)
		}
	}
}

func TestF015BlackHoleRefusesMoreOthersThanAttractionsVisited(t *testing.T) {
	g := effectstest.InMainPhase(t)
	opp := g.Seats[1]
	v := []uuid.UUID{
		effectstest.PushVanillaCreature(g, opp.ID, "V1", 2, 2),
		effectstest.PushVanillaCreature(g, opp.ID, "V2", 2, 2),
	}
	err := effectstest.CastCatalogSpellErr(t, g, "Black Hole", "Sorcery", f015BlackHole, []game.TargetRef{
		{Kind: game.TargetCard, ID: v[0], Slot: 0},
		{Kind: game.TargetCard, ID: v[1], Slot: 1},
	})
	if err == nil {
		t.Error("Black Hole accepted an \"other\" target with no Attraction visited this turn (X = 0)")
	}
}

func TestF015AnIncidentHasOccurredModesAndApology(t *testing.T) {
	setup := func() (*game.Game, uuid.UUID, uuid.UUID, uuid.UUID) {
		g := effectstest.InMainPhase(t)
		opp := g.Seats[1]
		bird := effectstest.PushVanillaCreature(g, opp.ID, "Bird", 1, 1)
		g.WithWriteLock(func() {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == bird {
					g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "flying")
				}
			}
		})
		ride := effectstest.PushAttraction(g, opp.ID, "Spinny Ride", spinnyRideOracle, 2, 3, 6)
		ogre := effectstest.PushVanillaCreature(g, opp.ID, "Ogre", 4, 4)
		return g, bird, ride, ogre
	}
	t.Run("both, apologizing", func(t *testing.T) {
		g, bird, ride, ogre := setup()
		me, opp := g.Seats[0], g.Seats[1]
		life := me.Life
		effectstest.B02cCastModalSpell(t, g, "An Incident Has Occurred", "Sorcery", f015Incident, []int{0, 1},
			[]game.TargetRef{effectstest.P1g3ModeCard(bird, 0), effectstest.P1g3ModeCard(ride, 1)})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(bird) || g.Battlefield.Contains(ride) {
			t.Error("a target survived")
		}
		if !g.Battlefield.Contains(ogre) {
			t.Error("an untargeted creature was destroyed")
		}
		if opp.Junkyard == nil || !opp.Junkyard.Contains(ride) {
			t.Error("the Attraction did not go to its owner's junkyard")
		}
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, me.ID)
		if c == nil {
			t.Fatalf("no apology prompt: %+v", g.PendingChoices)
		}
		if err := g.ResolveConfirm(c.ID, me.ID, true); err != nil {
			t.Fatalf("ResolveConfirm: %v", err)
		}
		if me.Life != life+3 {
			t.Errorf("life %d after apologizing, want %d", me.Life, life+3)
		}
	})
	t.Run("one, not apologizing", func(t *testing.T) {
		g, bird, ride, _ := setup()
		me := g.Seats[0]
		life := me.Life
		effectstest.B02cCastModalSpell(t, g, "An Incident Has Occurred", "Sorcery", f015Incident, []int{1},
			[]game.TargetRef{effectstest.P1g3ModeCard(ride, 0)})
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(bird) || g.Battlefield.Contains(ride) {
			t.Error("only the Attraction should be destroyed")
		}
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, me.ID)
		if c == nil {
			t.Fatalf("no apology prompt: %+v", g.PendingChoices)
		}
		if err := g.ResolveConfirm(c.ID, me.ID, false); err != nil {
			t.Fatalf("ResolveConfirm: %v", err)
		}
		if me.Life != life {
			t.Errorf("life %d without apologizing, want %d", me.Life, life)
		}
	})
}

func TestF015LifetimePassHolderEntersTappedOpensOnDeathAndReturnsOnASix(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	giveAttractionDeck(g, me, fillerAttractions(me.ID, 2)...)
	id := effectstest.CastAndResolveCreature(t, g, "\"Lifetime\" Pass Holder", "Creature — Zombie Guest", f015PassHolder)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, id); c == nil || !c.Tapped {
		t.Fatalf("the Pass Holder did not enter tapped: %+v", c)
	}
	before := len(g.Events)
	g.WithWriteLock(func() {
		g.DestroyPermanentsForEffect([]uuid.UUID{id})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if opened := attractionsOpened(g, me.ID, before); len(opened) != 1 {
		t.Fatalf("opened %v after it died, want one Attraction", opened)
	}
	if !me.Graveyard.Contains(id) {
		t.Fatal("the Pass Holder is not in the graveyard")
	}
	// A roll to visit that shows anything but a 6 does nothing.
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollToVisit, Actor: me.ID, Amount: 5})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(id) {
		t.Fatal("it returned on a 5")
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollToVisit, Actor: me.ID, Amount: 6})
	})
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Error("it did not return on a 6")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil && !c.Tapped {
		t.Error("it returned untapped: it enters tapped every time")
	}
}
