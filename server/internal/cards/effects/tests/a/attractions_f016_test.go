package testsa

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// attractions_f016_test.go — Unfinity Attractions and an Employee, gap batch
// f016 (#6479, S82). Each test drives the printed event through the engine.

const (
	f016DiscourtesyClerk = "0aafaef7-4827-4c80-87db-060f5be803f9"
	f016FoamKiosk        = "91da3f60-733f-42f9-9614-547ce53c0d7e"
	f016GiftShop         = "dd640def-3643-4fba-98f4-6b2815e96b10"
	f016HallOfMirrors    = "327b89dd-2ec5-4498-9ddb-c097851e69a3"
	f016HauntedHouse     = "fcd0ef3b-46dc-4a1c-8163-8c2319769419"
)

func TestF016CardsAreRegisteredFull(t *testing.T) {
	for _, id := range []string{f016DiscourtesyClerk, f016FoamKiosk, f016GiftShop, f016HallOfMirrors, f016HauntedHouse} {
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

func TestF016DiscourtesyClerkOpensAnAttractionAndDrawsAtEndStepWithThree(t *testing.T) {
	run := func(t *testing.T, attractions int) (draw, life int) {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		giveAttractionDeck(g, me, fillerAttractions(me.ID, 1)...)
		before := len(g.Events)
		effectstest.CastAndResolveCreature(t, g, "Discourtesy Clerk", "Creature — Vampire Employee", f016DiscourtesyClerk)
		effectstest.PassPriorityAroundTable(t, g)
		if opened := attractionsOpened(g, me.ID, before); len(opened) != 1 {
			t.Fatalf("opened %v on entry, want one Attraction", opened)
		}
		// The opened one is the first; add the rest.
		for i := 1; i < attractions; i++ {
			effectstest.PushAttraction(g, me.ID, "Filler Attraction", "", 1)
		}
		hand, hp := me.Hand.Size(), me.Life
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		return me.Hand.Size() - hand, hp - me.Life
	}
	if draw, life := run(t, 3); draw != 1 || life != 1 {
		t.Errorf("with three Attractions: drew %d and lost %d life, want 1 and 1", draw, life)
	}
	if draw, life := run(t, 2); draw != 0 || life != 0 {
		t.Errorf("with two Attractions: drew %d and lost %d life, want 0 and 0", draw, life)
	}
}

func TestF016FoamWeaponsKioskGivesACounterAndVigilance(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Ogre", 4, 4)
	effectstest.PushAttraction(g, me.ID, "Foam Weapons Kiosk", f016FoamKiosk, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no pick_target prompt")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, effectstest.FrCard(theirs)); err == nil {
		t.Error("an opponent's creature was accepted as the target")
	}
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, bear, game.CounterPlusOne); n != 1 {
		t.Errorf("%d +1/+1 counters, want 1", n)
	}
	if !effectstest.HasKeywordOf(g, bear, "vigilance") {
		t.Error("the creature has no vigilance")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF016HauntedHouseReturnsACreatureWithHasteAndExilesItAtYourNextEndStep(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	dead := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	effectstest.PushAttraction(g, me.ID, "Haunted House", f016HauntedHouse, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, dead)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, dead); c == nil {
		t.Fatal("the creature card did not return to the battlefield")
	}
	if !effectstest.HasKeywordOf(g, dead, "haste") {
		t.Error("the returned creature has no haste")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dead) {
		t.Error("the creature is still on the battlefield after your end step")
	}
	if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the creature is in %v, want exile", z)
	}
}

func TestF016HallOfMirrorsMakesTheOtherCreaturesYouControlCopiesThatArentLegendary(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	model := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Grand Ogre", TypeLine: "Legendary Creature — Ogre", Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID,
	})
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.PushAttraction(g, me.ID, "Hall of Mirrors", f016HallOfMirrors, effectstest.EveryNumber...)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, model)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, bear)
	if c.Name != "Grand Ogre" || c.CurrentPower() != 5 || !c.HasSubtype("Ogre") {
		t.Errorf("the Bear is %q %d/%d %q, want a copy of Grand Ogre", c.Name, c.CurrentPower(), c.CurrentToughness(), c.TypeLine)
	}
	if c.IsLegendary() {
		t.Error("the copy is legendary")
	}
	if m := effectstest.LayeredCard(t, g, model); m.Name != "Grand Ogre" || !m.IsLegendary() {
		t.Errorf("the chosen creature changed: %q %q", m.Name, m.TypeLine)
	}
	if o := effectstest.LayeredCard(t, g, theirs); o.Name != "Their Bear" {
		t.Errorf("an opponent's creature became %q", o.Name)
	}
	// Until end of turn.
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.DiscardIfOwed(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.Name != "Bear" {
		t.Errorf("after the turn the Bear is %q, want Bear", c.Name)
	}
}

func TestF016GiftShopOffersEachBulletOnceAndEachDoesItsThing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.PushAttraction(g, me.ID, "Gift Shop", f016GiftShop, effectstest.EveryNumber...)
	chosen := []int{}
	visit := func(want int) *game.PendingChoice {
		effectstest.RollToVisit(t, g, me.ID)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
		if c == nil {
			t.Fatalf("no mode pick for visit %d: %+v", len(chosen)+1, g.PendingChoices)
		}
		for _, used := range chosen {
			if slices.Contains(c.ModeOptionIndex, used) {
				t.Errorf("bullet %d is offered again after it was chosen", used)
			}
		}
		if !slices.Contains(c.ModeOptionIndex, want) {
			t.Fatalf("bullet %d is not on offer: %v", want, c.ModeOptionIndex)
		}
		if err := g.ResolveModePick(c.ID, me.ID, []int{want}); err != nil {
			t.Fatalf("mode: %v", err)
		}
		chosen = append(chosen, want)
		return c
	}
	count := func(name string) int {
		n, _ := effectstest.CountTokensNamed(g, me.ID, name)
		return n
	}
	visit(0)
	effectstest.PassPriorityAroundTable(t, g)
	if count("Balloon") != 1 {
		t.Errorf("%d Balloons, want 1", count("Balloon"))
	}
	visit(1)
	effectstest.PassPriorityAroundTable(t, g)
	if count("Teddy Bear") != 1 {
		t.Errorf("%d Teddy Bears, want 1", count("Teddy Bear"))
	}
	visit(2)
	effectstest.PassPriorityAroundTable(t, g)
	if count("Food") != 2 {
		t.Errorf("%d Foods, want 2", count("Food"))
	}
	visit(3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Counters[game.CounterTicket]; got != 3 {
		t.Errorf("%d ticket counters, want 3", got)
	}
	visit(4) // the sticker: asked, and may be declined with nothing chosen
	effectstest.PassPriorityAroundTable(t, g)
	// All five bullets are used: the sixth visit has nothing to choose and does nothing.
	before := len(g.Battlefield.Cards)
	effectstest.RollToVisit(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID); c != nil && len(c.ModeOptionIndex) > 0 {
		t.Errorf("a sixth visit still offers %v", c.ModeOptionIndex)
	}
	if len(g.Battlefield.Cards) != before {
		t.Error("a sixth visit changed the battlefield")
	}
}
