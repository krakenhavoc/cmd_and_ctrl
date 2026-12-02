package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planechase Anthology plane cards, S82 gap7 batch f008 (#6479).

var (
	PlaneNaarIsle      = effectstest.PlaneFixture{Oracle: "3e0bcf65-1eaf-440f-a59b-0b11e1106135", Name: "Naar Isle", TypeLine: "Plane — Wildfire"}
	PlaneOnakke        = effectstest.PlaneFixture{Oracle: "69f06edb-dade-4e94-b563-e36a05e567f0", Name: "Onakke Catacomb", TypeLine: "Plane — Shandalar"}
	PlaneMurasa        = effectstest.PlaneFixture{Oracle: "07cc253d-e23c-450c-bfaf-5cb6a3a588ce", Name: "Murasa", TypeLine: "Plane — Zendikar"}
	PlaneNornsDominion = effectstest.PlaneFixture{Oracle: "9d58f647-3f83-4f65-a944-c6236db7c422", Name: "Norn's Dominion", TypeLine: "Plane — New Phyrexia"}
	PlaneNaya          = effectstest.PlaneFixture{Oracle: "5ed6be01-af06-4f3d-8b43-ef8993c52c97", Name: "Naya", TypeLine: "Plane — Alara"}
	PlaneMinamo        = effectstest.PlaneFixture{Oracle: "6491f511-87e6-4504-84f5-fe5cf44768d7", Name: "Minamo", TypeLine: "Plane — Kamigawa"}
)

func gap7f008Colored(g *game.Game, owner uuid.UUID, name string, colors ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Colors: colors, Owner: owner, Controller: owner,
	})
}

func TestNaarIsleBurnsYouMoreEachUpkeep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneNaarIsle)
	g, _ := effectstest.NewPlaneGame(t, PlaneNaarIsle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	next := effectstest.ToNextUpkeep(t, g)
	life := next.Life
	effectstest.PassPriorityAroundTable(t, g)
	if next.Life != life-1 {
		t.Fatalf("first upkeep: %d damage to the planar controller, want 1", life-next.Life)
	}
	// The plane stays: the next upkeep is the following player's, with two counters.
	third := effectstest.ToNextUpkeep(t, g)
	life = third.Life
	effectstest.PassPriorityAroundTable(t, g)
	if third.Life != life-2 {
		t.Errorf("second upkeep: %d damage, want 2", life-third.Life)
	}
	if me.Life != 40 {
		t.Errorf("an earlier planar controller lost life: %d", me.Life)
	}
}

func TestNaarIsleChaosDealsThreeToAPlayer(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, PlaneNaarIsle)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	life := opp.Life
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("the target lost %d, want 3", life-opp.Life)
	}
	for _, ev := range g.Events {
		if ev.Kind == game.EventDealDamage && ev.Source != plane.InstanceID {
			t.Errorf("the damage source is %v, want Naar Isle", ev.Source)
		}
	}
}

func TestOnakkeCatacombMakesEveryCreatureBlackWithDeathtouch(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneOnakke)
	g, _ := effectstest.NewPlaneGame(t, PlaneOnakke)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := gap7f008Colored(g, me.ID, "Green Bear", "G")
	theirs := gap7f008Colored(g, opp.ID, "White Bear", "W")
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	g.BumpLayerVersionForTest()
	for name, id := range map[string]uuid.UUID{"own": mine, "opponent's": theirs} {
		c := effectstest.TmtB1Card(t, g, id)
		if cols := c.Effective().Colors; len(cols) != 1 || cols[0] != "B" {
			t.Errorf("%s creature has colors %v, want only black", name, cols)
		}
		if !effectstest.P1g2HasKeyword(g, id, "deathtouch") {
			t.Errorf("%s creature lacks deathtouch", name)
		}
	}
	if effectstest.P1g2HasKeyword(g, land, "deathtouch") {
		t.Error("a land got deathtouch")
	}
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.BumpLayerVersionForTest()
	if effectstest.P1g2HasKeyword(g, theirs, "deathtouch") {
		t.Error("deathtouch outlived the plane")
	}
}

func TestOnakkeCatacombChaosPumpsAndGivesFirstStrikeToYourCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneOnakke)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, mine); p != 3 || tough != 2 || !effectstest.P1g2HasKeyword(g, mine, "first strike") {
		t.Errorf("my creature is %d/%d first strike=%v, want 3/2 with first strike", p, tough, effectstest.P1g2HasKeyword(g, mine, "first strike"))
	}
	if p, _ := effectstest.MkmMPPT(t, g, theirs); p != 2 || effectstest.P1g2HasKeyword(g, theirs, "first strike") {
		t.Error("an opponent's creature was pumped")
	}
}

func TestMurasaLetsTheEnteringCreaturesControllerFetchABasic(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneMurasa)
	g, _ := effectstest.NewPlaneGame(t, PlaneMurasa)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ids := effectstest.SetLibraryTopFirst(opp,
		game.Card{Name: "Bear Card", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	bear := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID}
	opp.Hand.PushTop(bear)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bear.InstanceID); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Fatal("the planar controller was asked to search")
	}
	effectstest.AnswerSearchByID(t, g, opp.ID, ids[1])
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(ids[1]) {
		t.Fatal("the basic land was not put onto the battlefield")
	}
	if c, _ := g.LookupCardForEffect(ids[1]); !c.Tapped || c.Controller != opp.ID {
		t.Errorf("the land is tapped=%v under %v, want tapped under the creature's controller", c.Tapped, c.Controller)
	}
	// A token entering is not a nontoken creature.
	if err := g.CreateTokenForEffect(opp.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, 1); err != nil {
		t.Fatalf("CreateTokenForEffect: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, opp.ID) != nil {
		t.Error("a token entering offered a search")
	}
}

func TestMurasaChaosAnimatesALandForGood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneMurasa)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(bear)); err == nil {
		t.Fatal("a nonland permanent was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, land)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	g.BumpLayerVersionForTest()
	c := effectstest.TmtB1Card(t, g, land)
	if p, tough := effectstest.MkmMPPT(t, g, land); p != 4 || tough != 4 || !c.IsCreature() || !c.IsLand() {
		t.Errorf("the land is %d/%d creature=%v land=%v after the plane left; want a 4/4 creature that is still a land", p, tough, c.IsCreature(), c.IsLand())
	}
}

func TestNornsDominionWipesOnlyUnmarkedNonlandsWhenYouLeave(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneNornsDominion)
	g, _ := effectstest.NewPlaneGame(t, PlaneNornsDominion)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	marked := effectstest.B12Creature(g, me.ID, "Marked", "Creature — Bear", 2, 2)
	plain := effectstest.B12Creature(g, opp.ID, "Plain", "Creature — Bear", 2, 2)
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	land := effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(marked, "fate", 2) })
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(land, "fate", 1) })
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(plain) || g.Battlefield.Contains(rock) {
		t.Error("a nonland permanent without a fate counter survived")
	}
	if !g.Battlefield.Contains(marked) || !g.Battlefield.Contains(land) {
		t.Fatal("a permanent with a fate counter, or a land, was destroyed")
	}
	if effectstest.TmtB1Card(t, g, marked).Counters["fate"] != 0 || effectstest.TmtB1Card(t, g, land).Counters["fate"] != 0 {
		t.Error("fate counters remain after the planeswalk")
	}
}

func TestNornsDominionChaosMayMarkAPermanent(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneNornsDominion)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.TmtB1Card(t, g, bear).Counters["fate"] != 1 {
		t.Error("the fate counter was not put on the permanent")
	}
}

// gap7f008PlayLand plays a Forest from the active player's hand through the
// ordinary land-play check (no allowance bought for the test).
func gap7f008PlayLand(g *game.Game) error {
	me := g.Seats[g.Turn.ActiveSeat]
	land := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(land)
	return g.CastSpell(me.ID, land.InstanceID, game.CastSpellParams{Strict: true})
}

func TestNayaLetsYouPlayAnyNumberOfLands(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneNaya)
	g, _ := effectstest.NewPlaneGame(t, PlaneNaya)
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 4; i++ {
		if err := gap7f008PlayLand(g); err != nil {
			t.Fatalf("land %d under Naya: %v", i+1, err)
		}
	}
	// The next planar controller is the one who benefits, not the previous one.
	effectstest.ToNextUpkeep(t, g)
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		if err := gap7f008PlayLand(g); err != nil {
			t.Fatalf("land %d for the new planar controller: %v", i+1, err)
		}
	}
	// Planeswalking away takes it off: only one land that turn.
	effectstest.ToNextUpkeep(t, g)
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(g.Seats[g.Turn.ActiveSeat].ID) })
	effectstest.AdvanceToMain(t, g)
	if err := gap7f008PlayLand(g); err != nil {
		t.Fatalf("the first land after leaving Naya: %v", err)
	}
	if err := gap7f008PlayLand(g); err == nil {
		t.Error("a second land was played after leaving Naya")
	}
}

func TestNayaChaosPumpsForEachLand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneNaya)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	red := gap7f008Colored(g, me.ID, "Red Bear", "R")
	blue := gap7f008Colored(g, me.ID, "Blue Bear", "U")
	for range 3 {
		effectstest.B12Permanent(g, me.ID, "Mountain", "Basic Land — Mountain")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(blue)); err == nil {
		t.Fatal("a blue creature was accepted")
	}
	effectstest.AnswerPickTarget(t, g, red)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, red); p != 5 || tough != 5 {
		t.Errorf("the creature is %d/%d, want 5/5 (three lands)", p, tough)
	}
}

func TestMinamoLetsTheCasterDrawAndChaosReturnsBlueCards(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneMinamo)
	g, _ := effectstest.NewPlaneGame(t, PlaneMinamo)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	hand := opp.Hand.Size()
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventCast, Actor: opp.ID, CardID: uuid.New()}) })
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != hand+1 {
		t.Errorf("the caster drew %d, want 1", opp.Hand.Size()-hand)
	}
	// Chaos: each player may return a blue card from their own graveyard.
	myBlue := game.Card{InstanceID: uuid.New(), Name: "My Blue", TypeLine: "Sorcery", Colors: []string{"U"}, Owner: me.ID, Controller: me.ID}
	myRed := game.Card{InstanceID: uuid.New(), Name: "My Red", TypeLine: "Sorcery", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID}
	theirBlue := game.Card{InstanceID: uuid.New(), Name: "Their Blue", TypeLine: "Sorcery", Colors: []string{"U"}, Owner: opp.ID, Controller: opp.ID}
	me.Graveyard.PushTop(myBlue)
	me.Graveyard.PushTop(myRed)
	opp.Graveyard.PushTop(theirBlue)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, who := range []struct {
		p    *game.Player
		pick uuid.UUID
	}{{me, myBlue.InstanceID}, {opp, theirBlue.InstanceID}} {
		ch := effectstest.ChooseCardsChoiceFor(g, who.p.ID)
		if ch == nil {
			t.Fatalf("%s was not asked to return a blue card", who.p.Name)
		}
		if who.p == me && effectstest.ContainsID(ch.ChooseCards, myRed.InstanceID) {
			t.Error("a red card was offered")
		}
		effectstest.AnswerChooseCards(t, g, who.p.ID, who.pick)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !me.Hand.Contains(myBlue.InstanceID) || !opp.Hand.Contains(theirBlue.InstanceID) || me.Hand.Contains(myRed.InstanceID) {
		t.Error("the blue cards were not returned to their owners' hands")
	}
}
