package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 "buildable now" group (#5458): War of the Spark, Gatecrash and other
// cards whose pieces all landed on develop. Each test plays the real catalog
// entry through the engine.

const (
	bnJacesTriumph      = "bfcffe67-7db6-41bb-bfcc-400cbb8c8a9c"
	bnHeartwarming      = "011af4c1-e8ed-44bf-b7b5-dfdc18524cd0"
	bnIgniteTheBeacon   = "1f74d046-e695-4ad9-a27c-8ff1f30d4c23"
	bnNissasTriumph     = "8d4ef98d-228e-41ff-9133-53f0987e58d8"
	bnJacesRuse         = "59cbed39-a07e-491e-a95a-adafe19eb652"
	bnToppleTheStatue   = "3883f5de-92bf-4692-80e5-f03365bf7112"
	bnMindGrind         = "8965ca34-5ea2-4797-9093-5a8ee02bfa43"
	bnSoulDiviner       = "a7c5318f-e579-447e-9109-7d2e4b3d2c17"
	bnHatchetBully      = "860affd6-8f48-4630-b613-d147299b0355"
	bnWanderingMage     = "ac9c81a1-f444-4051-b309-f1af1b5df12a"
	bnProbe             = "f8d227b6-1627-4ea1-b815-887094497abf"
	bnSoulFoundry       = "47068c31-d07d-473c-aa89-6de8625f74df"
	bnRowen             = "eb44f5eb-1c6a-49f0-9751-23d167bf8288"
	bnKefnet            = "41d11144-32fc-4e45-a8db-3edb9dc0ce80"
	bnQuicksilver       = "0e7cf14a-6149-4ba9-b3f5-c5faf9f772bc"
	bnEarthlore         = "91fbffd1-0886-45fa-bf3e-4c9864458431"
	bnTourachsGate      = "03e27ebd-6141-4002-b41f-0bf9d6ec2908"
	bnPlaneswalkerTL    = "Legendary Planeswalker — "
	bnBasicForestTypeLn = "Basic Land — Forest"
)

func TestBuildableNowEveryCardIsRegisteredFull(t *testing.T) {
	want := map[string]string{
		bnJacesTriumph: "Jace's Triumph", bnHeartwarming: "Heartwarming Redemption", bnIgniteTheBeacon: "Ignite the Beacon",
		bnNissasTriumph: "Nissa's Triumph", bnJacesRuse: "Jace's Ruse", bnToppleTheStatue: "Topple the Statue",
		bnMindGrind: "Mind Grind", bnSoulDiviner: "Soul Diviner", bnHatchetBully: "Hatchet Bully",
		bnWanderingMage: "Wandering Mage", bnProbe: "Probe", bnSoulFoundry: "Soul Foundry", bnRowen: "Rowen",
		bnKefnet: "God-Eternal Kefnet", bnQuicksilver: "Quicksilver Fountain", bnEarthlore: "Earthlore",
		bnTourachsGate: "Tourach's Gate",
	}
	for oracle, name := range want {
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

// bnMain walks to the active player's precombat main phase and returns them.
func bnMain(t *testing.T, g *game.Game) *game.Player {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	return effectstest.Top100ActiveSeat(g)
}

// bnBeginSearch answers the "do you search?" question of a "you may search"
// clause with yes (CR 701.23), leaving the zone question open.
func bnBeginSearch(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil || !c.SearchIsUndecided() {
		t.Fatalf("no \"do you search?\" question open: %+v", c)
	}
	if err := g.BeginSearchLibrary(c.ID, me.ID); err != nil {
		t.Fatalf("BeginSearchLibrary: %v", err)
	}
}

func bnWalker(g *game.Game, owner uuid.UUID, name, subtype string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: bnPlaneswalkerTL + subtype,
		Counters: map[string]int{"loyalty": 5}, Owner: owner, Controller: owner,
	})
}

func bnFill(g *game.Game, p *game.Player, n int) {
	g.WithWriteLock(func() {
		for i := 0; i < n; i++ {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
	})
}

// --- Jace's Triumph ---------------------------------------------------------

func TestBuildableNowJacesTriumphDrawsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 5)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Jace's Triumph", "Sorcery", "{2}{U}", bnJacesTriumph, game.CastSpellParams{Strict: true})
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+2 {
		t.Errorf("hand %d, want %d", got, before+2)
	}
}

func TestBuildableNowJacesTriumphWithAJaceWalkerDrawsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 5)
	bnWalker(g, me.ID, "Jace, Vryn's Prodigy", "Jace")
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Jace's Triumph", "Sorcery", "{2}{U}", bnJacesTriumph, game.CastSpellParams{Strict: true})
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+3 {
		t.Errorf("hand %d, want %d", got, before+3)
	}
}

func TestBuildableNowJacesTriumphAnotherPlaneswalkerOrAJaceCreatureDoesNotCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 5)
	bnWalker(g, me.ID, "Gideon", "Gideon")
	effectstest.B12Push(g, me.ID, "Jace, a Creature", "Legendary Creature — Jace", "", 1, 1)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Jace's Triumph", "Sorcery", "{2}{U}", bnJacesTriumph, game.CastSpellParams{Strict: true})
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+2 {
		t.Errorf("hand %d, want %d", got, before+2)
	}
}

func TestBuildableNowJacesTriumphIsRefusedWithoutItsMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	id := effectstest.HandCardOf(g, me, "Jace's Triumph", "Sorcery", "{2}{U}", bnJacesTriumph)
	effectstest.FillPool(me, 2)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast {2}{U} with two colourless mana")
	}
}

// --- Heartwarming Redemption ------------------------------------------------

func TestBuildableNowHeartwarmingRedemptionDiscardsTheHandDrawsOneMoreAndGainsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 10)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	for i := 0; i < 3; i++ {
		effectstest.HandCardOf(g, me, "Held Card", "Creature — Bear", "{1}", "")
	}
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Heartwarming Redemption", "Instant", "{2}{R}{W}", bnHeartwarming, game.CastSpellParams{Strict: true})
	life := me.Life
	grave := me.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 4 {
		t.Errorf("hand %d, want 4 (three discarded, then 3 + 1 drawn)", got)
	}
	if got := me.Life; got != life+4 {
		t.Errorf("life %d, want %d (the four cards in hand)", got, life+4)
	}
	if got := me.Graveyard.Size(); got != grave+3+1 {
		t.Errorf("graveyard %d, want %d (three discards and the spell)", got, grave+4)
	}
}

func TestBuildableNowHeartwarmingRedemptionWithAnEmptyHandDrawsOneAndGainsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 10)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Heartwarming Redemption", "Instant", "{2}{R}{W}", bnHeartwarming, game.CastSpellParams{Strict: true})
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 || me.Life != life+1 {
		t.Errorf("hand %d, life %+d; want 1 card and 1 life", me.Hand.Size(), me.Life-life)
	}
}

func TestBuildableNowHeartwarmingRedemptionIsRefusedWithoutBothColours(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	id := effectstest.HandCardOf(g, me, "Heartwarming Redemption", "Instant", "{2}{R}{W}", bnHeartwarming)
	effectstest.FillPoolColored(me, "R", 4)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast {2}{R}{W} with only red mana")
	}
}

// --- Ignite the Beacon ------------------------------------------------------

func bnWalkerCard(name string) game.Card {
	return game.Card{Name: name, TypeLine: bnPlaneswalkerTL + "Test"}
}

func TestBuildableNowIgniteTheBeaconFindsUpToTwoPlaneswalkers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	ids := effectstest.SeedSearchLibrary(me, bnWalkerCard("Walker One"), bnWalkerCard("Walker Two"), bnWalkerCard("Walker Three"),
		effectstest.SearchTestLand("Grizzly Bears", "Creature — Bear"))
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 4)
	effectstest.CastFromHandForTest(t, g, me, "Ignite the Beacon", "Instant", "{4}{W}", bnIgniteTheBeacon, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	pc := effectstest.SearchPromptFor(g, me.ID)
	if pc == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.HasID(pc.SearchCards, ids[3]) {
		t.Error("the creature card was offered")
	}
	if !effectstest.HasID(pc.SearchCards, ids[0]) || !effectstest.HasID(pc.SearchCards, ids[2]) {
		t.Error("a planeswalker card was not offered")
	}
	before := me.Hand.Size()
	if err := g.ResolveSearchLibrary(pc.ID, me.ID, []uuid.UUID{ids[0], ids[1], ids[2]}); err == nil {
		t.Fatal("three cards taken by a search for up to two")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0], ids[2])
	if got := me.Hand.Size(); got != before+2 {
		t.Errorf("hand %d, want %d", got, before+2)
	}
}

func TestBuildableNowIgniteTheBeaconMayFindFewer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	effectstest.SeedSearchLibrary(me, bnWalkerCard("Walker One"))
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 4)
	effectstest.CastFromHandForTest(t, g, me, "Ignite the Beacon", "Instant", "{4}{W}", bnIgniteTheBeacon, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	before := me.Hand.Size()
	effectstest.AnswerSearchFailToFind(t, g, me.ID)
	if me.Hand.Size() != before {
		t.Error("a card moved to the hand on a failed search")
	}
}

// --- Nissa's Triumph --------------------------------------------------------

func bnForestLibrary(me *game.Player) []uuid.UUID {
	return effectstest.SeedSearchLibrary(me,
		effectstest.SearchTestLand("Forest", bnBasicForestTypeLn),
		effectstest.SearchTestLand("Forest", bnBasicForestTypeLn),
		effectstest.SearchTestLand("Forest", bnBasicForestTypeLn),
		effectstest.SearchTestLand("Island", "Basic Land — Island"),
		effectstest.SearchTestLand("Stomping Ground", "Land — Mountain Forest"),
	)
}

func TestBuildableNowNissasTriumphFindsUpToTwoBasicForests(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	ids := bnForestLibrary(me)
	effectstest.FillPoolColored(me, "G", 2)
	effectstest.CastFromHandForTest(t, g, me, "Nissa's Triumph", "Sorcery", "{G}{G}", bnNissasTriumph, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	pc := effectstest.SearchPromptFor(g, me.ID)
	if pc == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.HasID(pc.SearchCards, ids[3]) || effectstest.HasID(pc.SearchCards, ids[4]) {
		t.Error("an Island or a nonbasic Forest-typed land was offered")
	}
	if err := g.ResolveSearchLibrary(pc.ID, me.ID, ids[:3]); err == nil {
		t.Fatal("three Forests taken without a Nissa")
	}
	before := me.Hand.Size()
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0], ids[1])
	if got := me.Hand.Size(); got != before+2 {
		t.Errorf("hand %d, want %d", got, before+2)
	}
}

func TestBuildableNowNissasTriumphWithANissaFindsUpToThreeLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnWalker(g, me.ID, "Nissa, Who Shakes the World", "Nissa")
	ids := effectstest.SeedSearchLibrary(me,
		effectstest.SearchTestLand("Forest", bnBasicForestTypeLn),
		effectstest.SearchTestLand("Island", "Basic Land — Island"),
		effectstest.SearchTestLand("Stomping Ground", "Land — Mountain Forest"),
		effectstest.SearchTestLand("Grizzly Bears", "Creature — Bear"),
		effectstest.SearchTestLand("Swamp", "Basic Land — Swamp"),
	)
	effectstest.FillPoolColored(me, "G", 2)
	effectstest.CastFromHandForTest(t, g, me, "Nissa's Triumph", "Sorcery", "{G}{G}", bnNissasTriumph, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	pc := effectstest.SearchPromptFor(g, me.ID)
	if pc == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.HasID(pc.SearchCards, ids[3]) {
		t.Error("a nonland card was offered")
	}
	if err := g.ResolveSearchLibrary(pc.ID, me.ID, []uuid.UUID{ids[0], ids[1], ids[2], ids[4]}); err == nil {
		t.Fatal("four lands taken by a search for up to three")
	}
	before := me.Hand.Size()
	effectstest.AnswerSearchByID(t, g, me.ID, ids[1], ids[2], ids[4])
	if got := me.Hand.Size(); got != before+3 {
		t.Errorf("hand %d, want %d", got, before+3)
	}
}

func TestBuildableNowNissasTriumphIsRefusedWithOneMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	id := effectstest.HandCardOf(g, me, "Nissa's Triumph", "Sorcery", "{G}{G}", bnNissasTriumph)
	effectstest.FillPoolColored(me, "G", 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast {G}{G} with one green mana")
	}
}

// --- Jace's Ruse ------------------------------------------------------------

func TestBuildableNowJacesRuseBouncesTwoCreaturesAndFindsJaceInTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, opp.ID, "Bear C", "Creature — Bear", 2, 2)
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Jace, Arcane Strategist", TypeLine: bnPlaneswalkerTL + "Jace"},
		game.Card{Name: "Jace, Vryn's Prodigy", TypeLine: bnPlaneswalkerTL + "Jace"})
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.FillPool(me, 3)
	effectstest.CastFromHandForTest(t, g, me, "Jace's Ruse", "Sorcery", "{3}{U}{U}", bnJacesRuse, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(a, b)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(c) {
		t.Error("exactly the two targeted creatures should have left the battlefield")
	}
	bnBeginSearch(t, g, me)
	effectstest.AnswerSearchZones(t, g, me.ID, game.SearchZoneLibrary)
	pc := effectstest.SearchPromptFor(g, me.ID)
	if pc == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.HasID(pc.SearchCards, ids[1]) {
		t.Error("a Jace with another name was offered")
	}
	before := me.Hand.Size()
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0])
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d", got, before+1)
	}
}

func TestBuildableNowJacesRuseMayFindJaceInTheGraveyardWithoutShuffling(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	jace := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: jace, Name: "Jace, Arcane Strategist", TypeLine: bnPlaneswalkerTL + "Jace", Owner: me.ID, Controller: me.ID})
	})
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.FillPool(me, 3)
	effectstest.CastFromHandForTest(t, g, me, "Jace's Ruse", "Sorcery", "{3}{U}{U}", bnJacesRuse, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	bnBeginSearch(t, g, me)
	effectstest.AnswerSearchZones(t, g, me.ID, game.SearchZoneGraveyard)
	effectstest.AnswerSearchByID(t, g, me.ID, jace)
	if !effectstest.HandHasID(me, jace) {
		t.Error("Jace did not come from the graveyard to the hand")
	}
}

func TestBuildableNowJacesRuseWithNoTargetsStillSearches(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	effectstest.SeedSearchLibrary(me, game.Card{Name: "Jace, Arcane Strategist", TypeLine: bnPlaneswalkerTL + "Jace"})
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.FillPool(me, 3)
	effectstest.CastFromHandForTest(t, g, me, "Jace's Ruse", "Sorcery", "{3}{U}{U}", bnJacesRuse, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) == nil {
		t.Fatalf("no search after choosing no creatures: %+v", g.PendingChoices)
	}
}

// --- Topple the Statue ------------------------------------------------------

func TestBuildableNowToppleTheStatueTapsALandAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bnFill(g, me, 3)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plains", TypeLine: "Basic Land — Plains", Owner: opp.ID, Controller: opp.ID})
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Topple the Statue", "Instant", "{2}{W}", bnToppleTheStatue, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(land)})
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AlliTapped(t, g, land) || !g.Battlefield.Contains(land) {
		t.Error("the land should be tapped and still on the battlefield")
	}
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d", got, before+1)
	}
}

func TestBuildableNowToppleTheStatueDestroysAnArtifactCreatureAfterTappingIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	golem := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Topple the Statue", "Instant", "{2}{W}", bnToppleTheStatue, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(golem)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(golem) {
		t.Error("the artifact creature survived")
	}
}

func TestBuildableNowToppleTheStatueLeavesANonartifactAlive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Topple the Statue", "Instant", "{2}{W}", bnToppleTheStatue, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || !effectstest.AlliTapped(t, g, bear) {
		t.Error("the bear should be tapped, not destroyed")
	}
}

func TestBuildableNowToppleTheStatueNeedsATarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	id := effectstest.HandCardOf(g, me, "Topple the Statue", "Instant", "{2}{W}", bnToppleTheStatue)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast with no target")
	}
}
