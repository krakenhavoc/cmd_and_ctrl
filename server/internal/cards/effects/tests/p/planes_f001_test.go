package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_f001_test.go — March of the Machine Commander planes, S82 gap7
// batch f001 (#6479).

var (
	f001Bloodhill  = effectstest.PlaneFixture{Oracle: "ce8139b9-31f3-464d-86ea-7efbdbfce478", Name: "Bloodhill Bastion", TypeLine: "Plane — Equilor"}
	f001Enigma     = effectstest.PlaneFixture{Oracle: "93b3acc1-2d41-4f5f-9225-7a30ea2d8158", Name: "Enigma Ridges", TypeLine: "Plane — Echoir"}
	f001Esper      = effectstest.PlaneFixture{Oracle: "4eebfaf3-18da-4661-b6a5-d874585e170a", Name: "Esper", TypeLine: "Plane — Alara"}
	f001Gavony     = effectstest.PlaneFixture{Oracle: "2387edac-765b-4502-bd3d-88be8ba7d0a4", Name: "Gavony", TypeLine: "Plane — Innistrad"}
	f001Ghirapur   = effectstest.PlaneFixture{Oracle: "a7c6b72c-f9ec-4048-8e4c-99210e4e7b85", Name: "Ghirapur", TypeLine: "Plane — Avishkar"}
	f001Glimmer    = effectstest.PlaneFixture{Oracle: "43a23de7-0738-4b03-b87d-5a7d1144825c", Name: "Glimmervoid Basin", TypeLine: "Plane — Mirrodin"}
	f001Grove      = effectstest.PlaneFixture{Oracle: "3e553881-bac7-4830-b739-3b8c6aa0ded6", Name: "Grove of the Dreampods", TypeLine: "Plane — Fabacin"}
	f001Hedron     = effectstest.PlaneFixture{Oracle: "1f7daaf2-3206-4f52-928a-f5116b782367", Name: "Hedron Fields of Agadeem", TypeLine: "Plane — Zendikar"}
	f001InysHaen   = effectstest.PlaneFixture{Oracle: "61c5f2cb-f39c-487c-9786-a8dad4663f4f", Name: "Inys Haen", TypeLine: "Plane — Cridhe"}
	f001IsleVesuva = effectstest.PlaneFixture{Oracle: "f017380f-97db-4a36-b111-b257aa17ebaf", Name: "Isle of Vesuva", TypeLine: "Plane — Dominaria"}

	f001ShockOracle     = "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d"
	f001RaiseDeadOracle = "cbc9c731-181a-4f00-a7b0-eb7e56eac2ea"
)

func TestF001PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f001Bloodhill, f001Enigma, f001Esper, f001Gavony, f001Ghirapur,
		f001Glimmer, f001Grove, f001Hedron, f001InysHaen, f001IsleVesuva)
}

// f001Seats is the active player and the next seat.
func f001Seats(g *game.Game) (me, opp *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f001Settle puts any pending triggers on the stack and resolves the stack.
func f001Settle(t *testing.T, g *game.Game) {
	t.Helper()
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

// --- Bloodhill Bastion ---------------------------------------------------------

func TestF001BloodhillBastionGivesEnteringCreaturesDoubleStrikeAndHaste(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f001Bloodhill)
	effectstest.AdvanceToMain(t, g)
	_, opp := f001Seats(g)
	bear := effectstest.EnterCreature(t, g, opp.ID, "Their Bear", 2, 2)
	f001Settle(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "double strike") || !effectstest.HasEffectiveKeyword(t, g, bear, "haste") {
		t.Fatal("an opponent's entering creature lacks double strike or haste")
	}
	effectstest.EndTurn(t, g)
	if effectstest.HasEffectiveKeyword(t, g, bear, "double strike") || effectstest.HasEffectiveKeyword(t, g, bear, "haste") {
		t.Error("the keywords outlasted the turn")
	}
	_ = plane
}

func TestF001BloodhillBastionChaosFlickersANontokenCreature(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f001Bloodhill)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.PutCounters(t, g, bear, game.CounterPlusOne, 2)
	token := effectstest.PushVanillaCreature(g, me.ID, "My Token", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == token {
				g.Battlefield.Cards[i].TypeLine = "Token Creature — Bear"
			}
		}
	})
	rollBlank(t, g, me.ID)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatal("a blank triggered the chaos ability")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(token)); err == nil {
		t.Fatal("a token was accepted as \"target nontoken creature you control\"")
	}
	effectstest.AnswerPickTarget(t, g, bear)
	f001Settle(t, g)
	var back *game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Name == "My Bear" && c.Controller == me.ID {
			back = c
		}
	}
	if back == nil {
		t.Fatal("the flickered creature is not back on the battlefield")
	}
	if back.Counters[game.CounterPlusOne] != 0 {
		t.Error("the flickered creature kept its counters; it should be a new object")
	}
	// It entered again, so the plane's first ability gave it double strike.
	if !effectstest.HasEffectiveKeyword(t, g, back.InstanceID, "double strike") {
		t.Error("the returned creature did not trigger the plane's enters ability")
	}
}

// --- Enigma Ridges -------------------------------------------------------------

func TestF001EnigmaRidgesCatchesPlayersUpOnLands(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Enigma)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	for range 3 {
		effectstest.B12Permanent(g, opp.ID, "Island", "Basic Land — Island")
	}
	var forests []uuid.UUID
	g.WithWriteLock(func() {
		for range 3 {
			id := uuid.New()
			me.Library.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
			forests = append(forests, id)
		}
	})
	hand := me.Hand.Size()
	planeswalkToPlane(t, g, f001Enigma.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("the player behind on lands was not asked to search")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	if err := g.ResolveSearchLibrary(c.ID, me.ID, forests); err == nil {
		t.Fatal("three basics were accepted where the difference is two")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, forests[0], forests[1])
	for i := 0; i < 8; i++ {
		// The two players with no land each search for up to three.
		other := false
		for _, p := range g.Seats {
			if p.ID == me.ID {
				continue
			}
			if effectstest.SearchChoiceFor(g, p.ID) != nil {
				if p.ID == opp.ID {
					t.Fatal("the player with the most lands was asked to search")
				}
				effectstest.AnswerSearchFailToFind(t, g, p.ID)
				other = true
			}
		}
		if !other {
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+2 || !me.Hand.Contains(forests[0]) || !me.Hand.Contains(forests[1]) {
		t.Errorf("hand %d, want the two Forests found (%d)", me.Hand.Size(), hand+2)
	}
}

func TestF001EnigmaRidgesChaosDrawsThenPutsALand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Enigma)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	land := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	hand := me.Hand.Size()
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(land) {
		t.Error("the chosen land is not on the battlefield")
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d (one drawn, one land put down)", me.Hand.Size(), hand)
	}
}

// --- Esper ---------------------------------------------------------------------

func TestF001EsperDiscountsArtifactSpells(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Esper)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	rock, sorcery := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: rock, Name: "Test Rock", TypeLine: "Artifact", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: sorcery, Name: "Test Ritual", TypeLine: "Sorcery", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, sorcery, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a {2} sorcery was cast for one mana")
	}
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a {2} artifact for one mana under Esper: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF001EsperChaosMakesArtifactsAndGrantsKeywords(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Esper)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	white := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "White Knight", TypeLine: "Creature — Knight",
		Colors: []string{"W"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	red := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Red Ogre", TypeLine: "Creature — Ogre",
		Colors: []string{"R"}, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Knight", TypeLine: "Creature — Knight",
		Colors: []string{"W"}, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.LayeredCard(t, g, white).IsArtifact() {
		t.Error("the white creature did not become an artifact")
	}
	if effectstest.LayeredCard(t, g, red).IsArtifact() || effectstest.LayeredCard(t, g, theirs).IsArtifact() {
		t.Error("a red creature, or an opponent's white one, became an artifact")
	}
	for _, id := range []uuid.UUID{white, golem} {
		for _, kw := range []string{"vigilance", "menace", "lifelink"} {
			if !effectstest.HasEffectiveKeyword(t, g, id, kw) {
				t.Errorf("an artifact creature lacks %s", kw)
			}
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, red, "lifelink") || effectstest.HasEffectiveKeyword(t, g, theirs, "lifelink") {
		t.Error("a creature that is not an artifact creature you control gained lifelink")
	}
	effectstest.EndTurn(t, g)
	if effectstest.LayeredCard(t, g, white).IsArtifact() || effectstest.HasEffectiveKeyword(t, g, golem, "menace") {
		t.Error("the chaos effects outlasted the turn")
	}
}

// --- Gavony --------------------------------------------------------------------

func TestF001GavonyGivesVigilanceAndChaosIndestructible(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Gavony)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "vigilance") {
			t.Error("a creature lacks vigilance under Gavony")
		}
	}
	rollBlank(t, g, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, mine, "indestructible") {
		t.Error("my creature did not gain indestructible")
	}
	if effectstest.HasEffectiveKeyword(t, g, theirs, "indestructible") {
		t.Error("an opponent's creature gained indestructible")
	}
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	if effectstest.HasEffectiveKeyword(t, g, theirs, "vigilance") {
		t.Error("a face-down Gavony still grants vigilance")
	}
}

// --- Ghirapur ------------------------------------------------------------------

func TestF001GhirapurMakesArtifactsVehiclesAtCombat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Ghirapur)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	cart := effectstest.B12Permanent(g, me.ID, "Cart", "Artifact — Vehicle")
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, rock)
	if !c.HasSubtype("Vehicle") || c.CurrentPower() != 5 || c.CurrentToughness() != 3 || c.IsCreature() {
		t.Errorf("the Rock is %q %d/%d creature=%v, want a 5/3 Vehicle that is no creature yet", c.TypeLine, c.CurrentPower(), c.CurrentToughness(), c.IsCreature())
	}
	if !effectstest.HasEffectiveKeyword(t, g, rock, "trample") || !effectstest.HasEffectiveKeyword(t, g, rock, "haste") {
		t.Error("the Rock lacks trample or haste")
	}
	if effectstest.HasEffectiveKeyword(t, g, cart, "trample") {
		t.Error("a Vehicle artifact was changed")
	}
	if effectstest.LayeredCard(t, g, golem).HasSubtype("Vehicle") {
		t.Error("a creature artifact became a Vehicle")
	}
}

func TestF001GhirapurChaosReturnsANoncreatureArtifactCard(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Ghirapur)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	relic := effectstest.PushGraveyardCardWithTypeLineID(me, "Old Relic", "Artifact")
	golem := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Golem", "Artifact Creature — Golem")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(golem)); err == nil {
		t.Fatal("an artifact creature card was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, relic)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(relic) {
		t.Error("the noncreature artifact card did not return to hand")
	}
}

// --- Glimmervoid Basin ---------------------------------------------------------

func TestF001GlimmervoidBasinCopiesAShockForEachOtherPlayer(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f001Glimmer)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	life := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		life[p.ID] = p.Life
	}
	effectstest.CastCatalogSpell(t, g, "Shock", "Instant", f001ShockOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	if got := effectstest.PlaneTriggerControllers(g, plane.InstanceID); len(got) != 1 {
		t.Fatalf("the single-target instant triggered %d plane items, want 1", len(got))
	}
	picks := 0
	for i := 0; i < 64; i++ {
		if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
			if len(c.PickOptions) == 0 {
				t.Fatal("an order prompt with no options")
			}
			if err := g.ResolveOptionPick(c.ID, me.ID, 0); err != nil {
				t.Fatalf("order pick: %v", err)
			}
			picks++
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	if picks != 2 {
		t.Errorf("%d order picks for three copies, want 2", picks)
	}
	for _, p := range g.Seats {
		if p.Life != life[p.ID]-2 {
			t.Errorf("%s at %d life, want %d: every player is dealt 2 once", p.Name, p.Life, life[p.ID]-2)
		}
	}
}

func TestF001GlimmervoidBasinCopiesASpellForEachOtherGraveyardCard(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Glimmer)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	a := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead A", "Creature — Bear")
	b := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead B", "Creature — Bear")
	theirs := effectstest.PushGraveyardCardWithTypeLineID(opp, "Their Dead", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Raise Dead", "Sorcery", f001RaiseDeadOracle, []game.TargetRef{{Kind: game.TargetCard, ID: a}})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the spell and its copy did not return both creature cards")
	}
	if me.Hand.Contains(theirs) || !opp.Graveyard.Contains(theirs) {
		t.Error("a copy was made for a card the spell could not target")
	}
}

func TestF001GlimmervoidBasinChaosGivesEveryOtherPlayerACopy(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Glimmer)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		n, _ := effectstest.CountTokensNamed(g, p.ID, "Ogre")
		want := 1
		if p.ID == opp.ID {
			want = 0
		}
		if n != want {
			t.Errorf("%s has %d Ogre tokens, want %d", p.Name, n, want)
		}
	}
}

// --- Grove of the Dreampods ----------------------------------------------------

func TestF001GroveOfTheDreampodsRevealsUntilACreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Grove)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	var land1, land2, beast uuid.UUID
	g.WithWriteLock(func() {
		land1, land2, beast = uuid.New(), uuid.New(), uuid.New()
		me.Library.PushTop(game.Card{InstanceID: beast, Name: "Dream Beast", TypeLine: "Creature — Beast", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: land2, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: land1, Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	})
	planeswalkToPlane(t, g, f001Grove.Oracle)
	f001Settle(t, g)
	if !g.Battlefield.Contains(beast) {
		t.Fatal("the first creature card revealed is not on the battlefield")
	}
	cards := me.Library.Cards
	bottom := map[uuid.UUID]bool{}
	for _, c := range cards[:2] {
		bottom[c.InstanceID] = true
	}
	if top := cards[len(cards)-1].InstanceID; top == land1 || top == land2 {
		t.Error("a revealed land stayed on top of the library")
	}
	if !bottom[land1] || !bottom[land2] {
		t.Error("the revealed lands are not on the bottom of the library")
	}
}

func TestF001GroveOfTheDreampodsChaosReanimates(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Grove)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	dead := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Bear", "Creature — Bear")
	theirs := effectstest.PushGraveyardCardWithTypeLineID(opp, "Their Dead Bear", "Creature — Bear")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(theirs)); err == nil {
		t.Fatal("a card in an opponent's graveyard was accepted")
	}
	effectstest.AnswerPickTarget(t, g, dead)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dead) {
		t.Error("the creature card did not return to the battlefield")
	}
}

// --- Hedron Fields of Agadeem --------------------------------------------------

func TestF001HedronFieldsBarsBigCreaturesFromCombat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001Hedron)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	titan := effectstest.B12Creature(g, opp.ID, "Titan", "Creature — Giant", 7, 7)
	six := effectstest.B12Creature(g, me.ID, "Six", "Creature — Giant", 6, 6)
	effectstest.AssertRestrictions(t, g, titan, game.CantAttackOrBlock)
	effectstest.AssertRestrictions(t, g, six, 0)
	// A counter lifts the 6/6 to 7 power: it is barred too (finished power).
	effectstest.PutCounters(t, g, six, game.CounterPlusOne, 1)
	effectstest.AssertRestrictions(t, g, six, game.CantAttackOrBlock)

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var eldrazi uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Eldrazi" && c.Controller == me.ID && effects.IsToken(c) {
			eldrazi = c.InstanceID
		}
	}
	if eldrazi == uuid.Nil {
		t.Fatal("no Eldrazi token for the planar controller")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, eldrazi); p != 7 || tough != 7 || !effectstest.HasEffectiveKeyword(t, g, eldrazi, "annihilator 1") {
		t.Errorf("the Eldrazi is %d/%d, want a 7/7 with annihilator 1", p, tough)
	}
	effectstest.AssertRestrictions(t, g, eldrazi, game.CantAttackOrBlock)

	// Planeswalked away from, the plane bars nothing.
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	effectstest.AssertRestrictions(t, g, titan, 0)
}

// --- Inys Haen -----------------------------------------------------------------

func TestF001InysHaenMillsAndReturnsLandsWhenLeft(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001InysHaen)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	lib, yard := me.Library.Size(), me.Graveyard.Size()
	planeswalkToPlane(t, g, f001InysHaen.Oracle)
	// The harness walks away from the starting plane first (its
	// "planeswalk away" trigger, with no land card in a graveyard) and
	// back to it: two triggers to order.
	g.RunStateChecksForTest()
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	f001Settle(t, g)
	if me.Library.Size() != lib-3 || me.Graveyard.Size() != yard+3 {
		t.Fatalf("library %d graveyard %d, want three milled", me.Library.Size(), me.Graveyard.Size())
	}
	myLand := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Forest", "Basic Land — Forest")
	theirLand := effectstest.PushGraveyardCardWithTypeLineID(opp, "Dead Island", "Basic Land — Island")
	spell := effectstest.PushGraveyardCardWithTypeLineID(opp, "Dead Ritual", "Sorcery")
	g.WithWriteLock(func() { _ = g.PlaneswalkForEffect(me.ID) })
	f001Settle(t, g)
	for _, id := range []uuid.UUID{myLand, theirLand} {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok {
			t.Error("a land card did not return to the battlefield")
			continue
		}
		if !c.Tapped {
			t.Error("a returned land is untapped")
		}
	}
	if c, ok := effectstest.BattlefieldCard(g, theirLand); ok && c.Controller != opp.ID {
		t.Error("a land returned under someone other than its owner")
	}
	if !opp.Graveyard.Contains(spell) {
		t.Error("a nonland card left the graveyard")
	}
}

func TestF001InysHaenChaosReturnsANonlandCard(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001InysHaen)
	effectstest.AdvanceToMain(t, g)
	me, _ := f001Seats(g)
	land := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Forest", "Basic Land — Forest")
	spell := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Ritual", "Sorcery")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(land)); err == nil {
		t.Fatal("a land card was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(spell) {
		t.Error("the nonland card did not return to hand")
	}
}

// --- Isle of Vesuva ------------------------------------------------------------

func TestF001IsleOfVesuvaCopiesEnteringNontokenCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001IsleVesuva)
	effectstest.AdvanceToMain(t, g)
	_, opp := f001Seats(g)
	effectstest.EnterCreature(t, g, opp.ID, "Twin Bear", 2, 2)
	f001Settle(t, g)
	if n, _ := effectstest.CountTokensNamed(g, opp.ID, "Twin Bear"); n != 1 {
		t.Fatalf("the creature's controller has %d token copies, want 1 (a token copy entering makes no more)", n)
	}
	if n := effectstest.CountBattlefieldByName(g, "Twin Bear"); n != 2 {
		t.Errorf("%d Twin Bears, want the card and one copy", n)
	}
}

func TestF001IsleOfVesuvaChaosDestroysEveryCreatureWithTheName(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f001IsleVesuva)
	effectstest.AdvanceToMain(t, g)
	me, opp := f001Seats(g)
	a := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	named := effectstest.B12Permanent(g, opp.ID, "Bear", "Artifact")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, a)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			t.Error("a creature named Bear survived")
		}
	}
	if _, ok := effectstest.BattlefieldCard(g, other); !ok {
		t.Error("a creature with another name was destroyed")
	}
	if _, ok := effectstest.BattlefieldCard(g, named); !ok {
		t.Error("a noncreature permanent with the name was destroyed")
	}
}
