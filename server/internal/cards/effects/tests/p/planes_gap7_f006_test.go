package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planechase Anthology plane cards, S82 gap7 batch f006 (#6479).

var (
	PlaneFeedingGrounds = effectstest.PlaneFixture{Oracle: "b1eff630-b56c-48a5-ac21-836a60157b35", Name: "Feeding Grounds", TypeLine: "Plane — Muraganda"}
	PlaneFieldsOfSummer = effectstest.PlaneFixture{Oracle: "81a0d96a-7ac8-4947-8779-2102c9b33d38", Name: "Fields of Summer", TypeLine: "Plane — Moag"}
	PlaneGoldmeadow     = effectstest.PlaneFixture{Oracle: "f12400e5-8288-48e1-b3b7-0cc4f8d9ca67", Name: "Goldmeadow", TypeLine: "Plane — Lorwyn"}
)

// gap7f006Price is what `who` pays for a spell with this type line, mana cost and colors.
func gap7f006Price(t *testing.T, g *game.Game, who *game.Player, cost string, colors ...string) int {
	t.Helper()
	base, err := game.ParseCost(cost)
	if err != nil {
		t.Fatalf("ParseCost(%q): %v", cost, err)
	}
	out, err := g.ApplyCostModifiers(base, game.CostQuery{
		Card:       game.Card{InstanceID: uuid.New(), Name: "Spell", TypeLine: "Sorcery", ManaCost: cost, Colors: colors, Owner: who.ID, Controller: who.ID},
		Controller: who.ID, FromZone: game.ZoneHand,
	})
	if err != nil {
		t.Fatalf("ApplyCostModifiers: %v", err)
	}
	return out.ManaValue()
}

func TestFeedingGroundsRedAndGreenSpellsCostOneLess(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneFeedingGrounds)
	g, _ := effectstest.NewPlaneGame(t, PlaneFeedingGrounds)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	for _, tc := range []struct {
		who    *game.Player
		cost   string
		colors []string
		want   int
	}{
		{me, "{2}{R}", []string{"R"}, 2},
		{opp, "{2}{G}", []string{"G"}, 2},
		{opp, "{2}{R}{G}", []string{"R", "G"}, 2}, // both reductions apply
		{me, "{2}{W}", []string{"W"}, 3},
		{me, "{3}", nil, 3},
	} {
		if got := gap7f006Price(t, g, tc.who, tc.cost, tc.colors...); got != tc.want {
			t.Errorf("%s %v costs %d, want %d", tc.cost, tc.colors, got, tc.want)
		}
	}
}

func TestFeedingGroundsChaosPutsManaValueCounters(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneFeedingGrounds)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	three := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Three Drop", TypeLine: "Creature — Bear",
		ManaCost: "{2}{G}", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, three)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.TmtB1Card(t, g, three); c.Counters[game.CounterPlusOne] != 3 {
		t.Errorf("the creature has %d +1/+1 counters, want 3 (its mana value)", c.Counters[game.CounterPlusOne])
	}
}

func TestFieldsOfSummerLetsTheCasterGainTwo(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneFieldsOfSummer)
	g, _ := effectstest.NewPlaneGame(t, PlaneFieldsOfSummer)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	life, oppLife := me.Life, opp.Life
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventCast, Actor: opp.ID, CardID: uuid.New()}) })
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife+2 || me.Life != life {
		t.Errorf("caster life %+d, planar controller %+d; want +2 and 0", opp.Life-oppLife, me.Life-life)
	}
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventCast, Actor: opp.ID, CardID: uuid.New()}) })
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife+2 {
		t.Errorf("declining gained life anyway: %+d", opp.Life-oppLife)
	}
}

func TestFieldsOfSummerChaosMayGainTen(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneFieldsOfSummer)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	life := me.Life
	rollChaos(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Fatal("declining the chaos gain gained life")
	}
	rollChaos(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+10 {
		t.Errorf("life %+d after the chaos ability, want +10", me.Life-life)
	}
}

func gap7f006Goats(g *game.Game, who uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Goat" && c.Controller == who {
			n++
		}
	}
	return n
}

func TestGoldmeadowGivesTheLandsControllerThreeGoats(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneGoldmeadow)
	g, _ := effectstest.NewPlaneGame(t, PlaneGoldmeadow)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	land := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID}
	opp.Hand.PushTop(land)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, land.InstanceID); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := gap7f006Goats(g, opp.ID); got != 3 {
		t.Errorf("the land's controller has %d Goats, want 3", got)
	}
	if got := gap7f006Goats(g, me.ID); got != 0 {
		t.Errorf("the planar controller has %d Goats, want 0", got)
	}
	// A nonland permanent entering makes nothing.
	creature := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID}
	opp.Hand.PushTop(creature)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, creature.InstanceID); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := gap7f006Goats(g, opp.ID); got != 3 {
		t.Errorf("a creature entering changed the Goat count to %d", got)
	}
}

func TestGoldmeadowChaosMakesOneGoat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneGoldmeadow)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := gap7f006Goats(g, me.ID); got != 1 {
		t.Errorf("%d Goats after chaos, want 1", got)
	}
	var goat game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Goat" {
			goat = c
		}
	}
	if goat.Power != 0 || goat.Toughness != 1 || !goat.HasColor("W") {
		t.Errorf("the token is %d/%d, colors %v; want a 0/1 white Goat", goat.Power, goat.Toughness, goat.Colors)
	}
}

var PlaneEdgeOfMalacol = effectstest.PlaneFixture{Oracle: "cb467901-a68d-4922-8ceb-867b582c8fe7", Name: "Edge of Malacol", TypeLine: "Plane — Belenon"}

func TestEdgeOfMalacolPutsCountersInsteadOfUntapping(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneEdgeOfMalacol)
	g, _ := effectstest.NewPlaneGame(t, PlaneEdgeOfMalacol)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	tapped := effectstest.B12Creature(g, me.ID, "Tapped Bear", "Creature — Bear", 2, 2)
	fresh := effectstest.B12Creature(g, me.ID, "Fresh Bear", "Creature — Bear", 2, 2)
	land := effectstest.B12Permanent(g, me.ID, "Tapped Land", "Land")
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{tapped, land} {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].Tapped = true
				}
			}
		}
	})
	// Around the table to this player's next untap step.
	for range g.Seats {
		effectstest.EndTurn(t, g)
	}
	if g.Seats[g.Turn.ActiveSeat].ID != me.ID {
		t.Fatalf("the turn is not back to the first player")
	}
	if c := effectstest.TmtB1Card(t, g, tapped); !c.Tapped || c.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("tapped creature: tapped=%v counters=%d; want it still tapped with two +1/+1 counters", c.Tapped, c.Counters[game.CounterPlusOne])
	}
	if c := effectstest.TmtB1Card(t, g, fresh); c.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("an untapped creature got %d counters; it would not have untapped", c.Counters[game.CounterPlusOne])
	}
	if c := effectstest.TmtB1Card(t, g, land); c.Tapped {
		t.Error("the replacement held a land: it names creatures")
	}
}

func TestEdgeOfMalacolChaosUntapsYourCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneEdgeOfMalacol)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if id := g.Battlefield.Cards[i].InstanceID; id == mine || id == theirs {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TmtB1Card(t, g, mine).Tapped {
		t.Error("the planar controller's creature stayed tapped")
	}
	if !effectstest.TmtB1Card(t, g, theirs).Tapped {
		t.Error("an opponent's creature was untapped")
	}
	if effectstest.TmtB1Card(t, g, mine).Counters[game.CounterPlusOne] != 0 {
		t.Error("the chaos untap was replaced by counters")
	}
}

var PlaneFurnaceLayer = effectstest.PlaneFixture{Oracle: "1799d361-85e7-4c04-aa04-6f83e6499573", Name: "Furnace Layer", TypeLine: "Plane — New Phyrexia"}

// gap7f006SetHands gives every seat a hand of exactly one card of this type.
func gap7f006SetHands(g *game.Game, typeLine string) {
	for _, p := range g.Seats {
		for p.Hand.Size() > 0 {
			_, _ = p.Hand.PopTop()
		}
		if typeLine != "" {
			p.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Card", TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
		}
	}
}

func gap7f006Discarder(g *game.Game) *game.Player {
	var who *game.Player
	for _, p := range g.Seats {
		if effectstest.DiscardChoiceFor(g, p.ID) != nil {
			if who != nil {
				return nil // two prompts: more than one player was picked
			}
			who = p
		}
	}
	return who
}

func TestFurnaceLayerALandDiscardCostsThreeLife(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneFurnaceLayer)
	g, _ := effectstest.NewPlaneGame(t, PlaneFurnaceLayer)
	effectstest.AdvanceToMain(t, g)
	gap7f006SetHands(g, "Basic Land — Forest")
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	planeswalkToPlane(t, g, PlaneFurnaceLayer.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	who := gap7f006Discarder(g)
	if who == nil {
		t.Fatal("exactly one player should have been asked to discard")
	}
	effectstest.AnswerDiscard(t, g, who.ID, who.Hand.Cards[0].InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := lives[p.ID]
		if p.ID == who.ID {
			want -= 3
		}
		if p.Life != want {
			t.Errorf("%s has life %d, want %d", p.Name, p.Life, want)
		}
	}
	if who.Hand.Size() != 0 || who.Graveyard.Size() == 0 {
		t.Error("the chosen player did not discard their card")
	}
}

func TestFurnaceLayerANonlandDiscardCostsNoLife(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneFurnaceLayer)
	effectstest.AdvanceToMain(t, g)
	gap7f006SetHands(g, "Sorcery")
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	planeswalkToPlane(t, g, PlaneFurnaceLayer.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	who := gap7f006Discarder(g)
	if who == nil {
		t.Fatal("exactly one player should have been asked to discard")
	}
	effectstest.AnswerDiscard(t, g, who.ID, who.Hand.Cards[0].InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != lives[p.ID] {
			t.Errorf("%s lost life for a nonland discard", p.Name)
		}
	}
}

func TestFurnaceLayerEmptyHandsDoNothingAndUpkeepRepeats(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneFurnaceLayer)
	effectstest.AdvanceToMain(t, g)
	gap7f006SetHands(g, "")
	planeswalkToPlane(t, g, PlaneFurnaceLayer.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if who := gap7f006Discarder(g); who != nil {
		t.Errorf("%s was asked to discard from an empty hand", who.Name)
	}
	next := effectstest.ToNextUpkeep(t, g)
	gap7f006SetHands(g, "Sorcery")
	effectstest.PassPriorityAroundTable(t, g)
	if who := gap7f006Discarder(g); who == nil {
		t.Errorf("the upkeep of %s (the new planar controller) did not ask anyone to discard", next.Name)
	}
}

func TestFurnaceLayerChaosMayDestroyANonlandPermanent(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneFurnaceLayer)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(land)); err == nil {
		t.Fatal("a land was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the nonland permanent was not destroyed")
	}
}

var PlaneBant = effectstest.PlaneFixture{Oracle: "82e67c57-6d7a-44cc-ba63-77ce887ab075", Name: "Bant", TypeLine: "Plane — Alara"}

func TestBantGivesEveryCreatureExalted(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneBant)
	g, _ := effectstest.NewPlaneGame(t, PlaneBant)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bystander", "Creature — Bear", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	g.BumpLayerVersionForTest()
	effectstest.AttackWith(t, g, opp.ID, a)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	// Two creatures under its controller's control, each with exalted: +2/+2.
	if p, tough := effectstest.MkmMPPT(t, g, a); p != 4 || tough != 4 {
		t.Errorf("the lone attacker is %d/%d, want 4/4 (two instances of exalted)", p, tough)
	}
}

func TestBantChaosPutsADivinityCounterAndIndestructible(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneBant)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	red := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Red Bear", TypeLine: "Creature — Bear",
		Colors: []string{"R"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	green := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Green Bear", TypeLine: "Creature — Bear",
		Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(red)); err == nil {
		t.Fatal("a red creature was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, green)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.TmtB1Card(t, g, green)
	if c.Counters["divinity"] != 1 || !effectstest.P1g2HasKeyword(g, green, "indestructible") {
		t.Fatalf("divinity counters %d, indestructible %v; want 1 and true", c.Counters["divinity"], effectstest.P1g2HasKeyword(g, green, "indestructible"))
	}
	// It outlives the plane.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.BumpLayerVersionForTest()
	if !effectstest.P1g2HasKeyword(g, green, "indestructible") {
		t.Error("indestructible ended with the plane; it lasts as long as the counter")
	}
	// And it ends with the counter.
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(green, "divinity", -1) })
	g.BumpLayerVersionForTest()
	if effectstest.P1g2HasKeyword(g, green, "indestructible") {
		t.Error("indestructible outlived the divinity counter")
	}
}

var PlaneCliffsideMarket = effectstest.PlaneFixture{Oracle: "b21a71d7-f236-43e2-b576-0b5c9280f0cc", Name: "Cliffside Market", TypeLine: "Plane — Mercadia"}

func TestCliffsideMarketMayExchangeLifeTotalsOnPlaneswalk(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneCliffsideMarket)
	g, _ := effectstest.NewPlaneGame(t, PlaneCliffsideMarket)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	g.WithWriteLock(func() { me.Life, opp.Life = 7, 31 })
	planeswalkToPlane(t, g, PlaneCliffsideMarket.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 7 || opp.Life != 31 {
		t.Fatalf("declining changed life totals: %d and %d", me.Life, opp.Life)
	}
	next := effectstest.ToNextUpkeep(t, g)
	third := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() { next.Life, third.Life = 9, 31 })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, third.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, next.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if next.Life != 31 || third.Life != 9 {
		t.Errorf("after the upkeep exchange the players have %d and %d, want 31 and 9", next.Life, third.Life)
	}
}

func TestCliffsideMarketChaosExchangesTwoPermanentsThatShareAType(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneCliffsideMarket)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Giant", 5, 5)
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, mine)
	if ch := effectstest.PickTargetPrompt(t, g); ch != nil {
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(rock)); err == nil {
			t.Fatal("an artifact was accepted as the second target for a creature")
		}
	}
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.TmtB1Card(t, g, mine); c.Controller != opp.ID {
		t.Errorf("my creature is controlled by %v, want the opponent", c.Controller)
	}
	if c := effectstest.TmtB1Card(t, g, theirs); c.Controller != me.ID {
		t.Errorf("their creature is controlled by %v, want me", c.Controller)
	}
}
