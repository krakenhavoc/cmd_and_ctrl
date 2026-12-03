package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f062_cards_test.go — gap7 batch f062 (#6479). Each test plays the
// real catalog entry and asserts what its text says.

const (
	f062Lander     = "a8786e37-8985-4406-b39f-af7017f11e10"
	f062Bicycle    = "d4a911af-95fa-47a5-8564-cdf210120b01"
	f062LifeStake  = "ab493514-adec-4704-8db0-53863cd590fe"
	f062Delver     = "14fbd5af-5675-4809-8165-af8924a3f0e9"
	f062Cobra      = "21c66372-8ae8-447c-92df-b56c9ffebd43"
	f062Conference = "5552e875-f516-463c-b50f-d2cf54332545"
)

func TestF062CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f062Lander: "Lander Rizzi", f062Bicycle: "Leisure Bicycle", f062LifeStake: "Life at Stake",
		f062Delver: "Literal Delver of Secrets", f062Cobra: "Locus Cobra", f062Conference: "Mana Conference",
	} {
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

func TestF062LiteralDelverHasDelveAndFlying(t *testing.T) {
	spec, _ := effects.Lookup(f062Delver)
	if !spec.Delve || !slices.Contains(spec.PrintedKeywords, "flying") {
		t.Errorf("delve=%v keywords=%v, want delve and flying", spec.Delve, spec.PrintedKeywords)
	}
}

func TestF062LanderRizziMakesXLandersAndGrowsForEachLander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rizzi := effectstest.CastXSpell(t, g, "Lander Rizzi", "Legendary Artifact Creature — Lander Rogue", f062Lander, "{X}{G}{G}", 2, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for len(g.PendingChoices) > 0 {
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !g.Battlefield.Contains(rizzi) {
		t.Fatal("Lander Rizzi is not on the battlefield")
	}
	landers := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && effects.IsToken(c) && c.HasSubtype("Lander") {
			landers++
		}
	}
	if landers != 2 {
		t.Fatalf("%d Lander tokens, want 2", landers)
	}
	// Itself and the two tokens are Landers entering under its controller's control.
	if got := effectstest.PlusOnes(g, rizzi); got != 3 {
		t.Errorf("%d +1/+1 counters, want 3 (Rizzi and two Lander tokens)", got)
	}
}

func TestF062LanderRizziSacrificesItselfToFetchABasicLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	rizzi := effectstest.B12Push(g, me.ID, "Lander Rizzi", "Legendary Artifact Creature — Lander Rogue", f062Lander, 1, 1)
	forest := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, rizzi, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, forest)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rizzi) {
		t.Error("Lander Rizzi was not sacrificed")
	}
	if !g.Battlefield.Contains(forest) || !effectstest.IsTapped(g, forest) {
		t.Error("the Forest is not on the battlefield tapped")
	}
}

func TestF062LeisureBicycleExploresACrewer(t *testing.T) {
	s := effectstest.NewCrewScene(t)
	bike := s.PushVehicle("Leisure Bicycle", f062Bicycle, 2, 1)
	crewer := s.PushCreature("Crewer", "Creature — Human", 1, 1)
	idle := s.PushCreature("Idle", "Creature — Human", 1, 1)
	effectstest.PushLibraryCardForTest(s.Me, game.Card{Name: "Top Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"})
	s.CrewAndResolve(t, bike, 0, crewer)
	effectstest.DeclareAttack(t, s.G, s.Opp.ID, bike)
	pick := effectstest.LatestPickTarget(s.G, s.Me.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if slices.Contains(pick.PickTargetCards, idle) || !slices.Contains(pick.PickTargetCards, crewer) {
		t.Fatalf("offered %v, want only the crewer", pick.PickTargetCards)
	}
	effectstest.PickTriggerTarget(t, s.G, s.Me.ID, crewer)
	effectstest.PassPriorityAroundTable(t, s.G)
	if got := effectstest.PlusOnes(s.G, crewer); got != 1 {
		t.Errorf("%d +1/+1 counters on the crewer, want 1 (it explored a nonland card)", got)
	}
	if got := effectstest.PlusOnes(s.G, idle); got != 0 {
		t.Errorf("the idle creature has %d counters", got)
	}
}

func TestF062LocusCobraAddsManaAndGrowsOnlyForALocusOrSphere(t *testing.T) {
	for _, tc := range []struct {
		typeLine string
		counters int
	}{{"Basic Land — Forest", 0}, {"Land — Locus", 1}, {"Land — Sphere", 1}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		cobra := effectstest.B12Push(g, me.ID, "Locus Cobra", "Creature — Phyrexian Snake", f062Cobra, 1, 1)
		effectstest.B31PlayLand(t, g, "Some Land", tc.typeLine, "")
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.ResolveManaPickAnyColor(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.PlusOnes(g, cobra); got != tc.counters {
			t.Errorf("%s: %d counters, want %d", tc.typeLine, got, tc.counters)
		}
	}
}

func TestF062LifeAtStakeExilesWhenYourNumberIsHighest(t *testing.T) {
	for _, tc := range []struct {
		mine, theirs int
		exiled       bool
		myLoss       int
		theirLoss    int
	}{
		{5, 2, true, 5, 0},
		{2, 5, false, 0, 5},
		{3, 3, true, 3, 3},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
		myLife, oppLife := me.Life, opp.Life
		effectstest.FillPoolColored(me, "B", 1)
		effectstest.CastFromHandForTest(t, g, me, "Life at Stake", "Instant", "{B}", f062LifeStake,
			game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(victim)})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerNumber(t, g, me.ID, tc.mine)
		effectstest.AnswerNumber(t, g, opp.ID, tc.theirs)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(victim) == tc.exiled {
			t.Errorf("%d vs %d: creature on the battlefield=%v, want exiled=%v", tc.mine, tc.theirs, g.Battlefield.Contains(victim), tc.exiled)
		}
		if got := myLife - me.Life; got != tc.myLoss {
			t.Errorf("%d vs %d: I lost %d life, want %d", tc.mine, tc.theirs, got, tc.myLoss)
		}
		if got := oppLife - opp.Life; got != tc.theirLoss {
			t.Errorf("%d vs %d: they lost %d life, want %d", tc.mine, tc.theirs, got, tc.theirLoss)
		}
	}
}

func TestF062LifeAtStakeOnYourOwnCreatureAsksOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	life := me.Life
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.CastFromHandForTest(t, g, me, "Life at Stake", "Instant", "{B}", f062LifeStake,
		game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(mine)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) {
		t.Error("the creature was not exiled")
	}
	if me.Life != life-4 {
		t.Errorf("life %d, want %d", me.Life, life-4)
	}
	_ = uuid.Nil
}

func TestF062ManaConferenceGainsEveryVotedBasicLandType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	land := effectstest.EnterFromHand(t, g, me.ID, "Mana Conference", "Land", f062Conference)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.VoteRound(t, g, "Forest", "Island", "Forest", "Swamp")
	effectstest.PassPriorityAroundTable(t, g)
	eff := effectstest.LayeredCard(t, g, land).Effective()
	for _, want := range []string{"Forest", "Island", "Swamp"} {
		if !effects.HasFold(eff.Subtypes, want) {
			t.Errorf("subtypes %v lack %s", eff.Subtypes, want)
		}
	}
	for _, not := range []string{"Plains", "Mountain"} {
		if effects.HasFold(eff.Subtypes, not) {
			t.Errorf("subtypes %v have %s, which nobody named", eff.Subtypes, not)
		}
	}
}

const f062LifeCloud = "742bd7b1-3c66-48e3-a869-08f1b6c83b78"

func TestF062LifeCloudGainsDrawsAndReturnsXCreaturesThenXLandsForEachPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	myBear := effectstest.PushGraveyardCardTyped(me, "My Bear", "Creature — Bear")
	myOther := effectstest.PushGraveyardCardTyped(me, "My Other Bear", "Creature — Bear")
	myForest := effectstest.PushGraveyardCardTyped(me, "My Forest", "Basic Land — Forest")
	theirBear := effectstest.PushGraveyardCardTyped(opp, "Their Bear", "Creature — Bear")
	theirPlains := effectstest.PushGraveyardCardTyped(opp, "Their Plains", "Basic Land — Plains")
	theirSpare := effectstest.PushGraveyardCardTyped(opp, "Their Spare Plains", "Basic Land — Plains")
	myLife, oppLife := me.Life, opp.Life
	myHand, oppHand := len(me.Hand.Cards), len(opp.Hand.Cards)
	effectstest.CastXSpell(t, g, "Life Cloud", "Sorcery", f062LifeCloud, "{X}{W}{W}{W}", 1, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife+1 || opp.Life != oppLife+1 {
		t.Errorf("life %d / %d, want +1 each", me.Life-myLife, opp.Life-oppLife)
	}
	if len(me.Hand.Cards) != myHand+1 || len(opp.Hand.Cards) != oppHand+1 {
		t.Errorf("hands grew by %d / %d, want 1 each", len(me.Hand.Cards)-myHand, len(opp.Hand.Cards)-oppHand)
	}
	// Each player is asked for one creature, then one land, from their own graveyard.
	picks := map[uuid.UUID][]uuid.UUID{me.ID: {myBear, myForest}, opp.ID: {theirBear, theirPlains}}
	for i := 0; i < 8 && len(g.PendingChoices) > 0; i++ {
		answered := false
		for _, p := range []*game.Player{me, opp} {
			c := effectstest.ChooseCardsChoiceFor(g, p.ID)
			if c == nil {
				continue
			}
			for _, want := range picks[p.ID] {
				if slices.Contains(c.ChooseCards, want) {
					effectstest.AnswerChooseCards(t, g, p.ID, want)
					answered = true
					break
				}
			}
		}
		if !answered {
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{myBear, myForest, theirBear, theirPlains} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%v did not return to the battlefield", id)
		}
	}
	for _, id := range []uuid.UUID{myOther, theirSpare} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%v returned though only X=1 of each was asked", id)
		}
	}
}

const f062ManaMax = "10c2584a-17b2-457c-aca6-e7b6f9d7a6e4"

func TestF062ManaMaxDamagesTheActivePlayerForTheirUntappedLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Mana Max, Afterburner", "Legendary Creature — Human Survivor Pilot", f062ManaMax, 4, 4)
	for i := 0; i < 3; i++ {
		effectstest.PushLand(g, me.ID, "Forest")
	}
	tapped := effectstest.PushLand(g, me.ID, "Tapped Forest")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == tapped {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	life := me.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-3 {
		t.Errorf("life %d, want %d (three untapped lands)", me.Life, life-3)
	}
}

func TestF062ManaMaxMakesTreasureForTheOpponentsOfAPlayerWhoLosesMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Mana Max, Afterburner", "Legendary Creature — Human Survivor Pilot", f062ManaMax, 4, 4)
	effectstest.FillPool(opp, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountTreasures(g, opp.ID); got != 0 {
		t.Errorf("the player who lost mana has %d Treasures, want 0", got)
	}
	for _, p := range []*game.Player{me, g.Seats[2], g.Seats[3]} {
		if got := effectstest.CountTreasures(g, p.ID); got != 1 {
			t.Errorf("%s has %d Treasures, want 1", p.Name, got)
		}
	}
}

const f062Maeve = "5216f55c-1e8c-4412-bd0e-d933a1b7aee1"

func TestF062MaeveKeepsEveryRoleGrowsAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	maeve := effectstest.B12Push(g, me.ID, "Maeve, Wearer of Many Hats", "Legendary Creature — Human Peasant", f062Maeve, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	hand := len(me.Hand.Cards)
	effectstest.GiveRole(t, g, effects.RoleMonster, maeve, me.ID)
	effectstest.GiveRole(t, g, effects.RoleWicked, maeve, me.ID)
	effectstest.GiveRole(t, g, effects.RoleRoyal, maeve, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	roles := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsRole() && c.IsAttachedTo(maeve) {
			roles++
		}
	}
	if roles != 3 {
		t.Fatalf("%d Roles on Maeve, want 3 (two of mine and one of theirs)", roles)
	}
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d cards, want 2 (one for each Role I attached, none for theirs)", got)
	}
	// The Monster Role gives +1/+1 and trample, the Wicked +1/+1, the Royal +1/+1: three Roles of her own.
	if got := effectstest.EffectivePower(t, g, maeve); got < 1+3 {
		t.Errorf("Maeve's power %d, want at least 4 (1 + one per Role)", got)
	}
	// Any other creature still keeps only one Role of mine.
	effectstest.GiveRole(t, g, effects.RoleMonster, bear, me.ID)
	effectstest.GiveRole(t, g, effects.RoleWicked, bear, me.ID)
	on := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsRole() && c.IsAttachedTo(bear) {
			on++
		}
	}
	if on != 1 {
		t.Errorf("%d of my Roles on the Bear, want 1", on)
	}
}

const f062Luxior = "8329c5c5-230b-4db8-9316-ae6c83d0c904"

func TestF062LuxiorAndShadowspearEquipsAWalkerAndGivesTrampleAndLifelink(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMain(t, g)
	effectstest.FillPool(me, 3)
	gear := effectstest.PushCatalogPermanent(g, me.ID, "Luxior and Shadowspear", "Legendary Artifact — Equipment", f062Luxior, false)
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Walker", TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: 3, Counters: map[string]int{game.CounterLoyalty: 3},
		Owner: me.ID, Controller: me.ID,
	})
	if err := g.ActivateCatalogAbility(me.ID, gear, 1, game.ActivateAbilityParams{
		Targets: effectstest.CardTarget(walker)}); err != nil {
		t.Fatalf("equip a planeswalker: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c := effectstest.FindBattlefieldCardByID(g, walker)
	if c == nil || c.IsPlaneswalker() || !c.IsCreature() {
		t.Fatal("the equipped permanent should be a creature that is not a planeswalker")
	}
	if p, tough := effectstest.SauronPT(t, g, walker); p != 3 || tough != 3 {
		t.Errorf("the equipped walker is %d/%d, want 3/3", p, tough)
	}
	for _, kw := range []string{"trample", "lifelink"} {
		if !effectstest.HasEffectiveAbility(t, g, walker, kw) {
			t.Errorf("the equipped permanent lacks %s", kw)
		}
	}
}

func TestF062LuxiorAndShadowspearStripsOpponentsHexproofAndIndestructible(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	gear := effectstest.PushCatalogPermanent(g, me.ID, "Luxior and Shadowspear", "Legendary Artifact — Equipment", f062Luxior, false)
	tough := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Tough Guy", TypeLine: "Creature — Golem", Power: 2, Toughness: 2,
		Keywords: []string{"hexproof", "indestructible"}, Owner: opp.ID, Controller: opp.ID,
	})
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "My Guy", TypeLine: "Creature — Golem", Power: 2, Toughness: 2,
		Keywords: []string{"hexproof"}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, gear, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"hexproof", "indestructible"} {
		if effectstest.HasEffectiveAbility(t, g, tough, kw) {
			t.Errorf("the opponent's creature still has %s", kw)
		}
	}
	if !effectstest.HasEffectiveAbility(t, g, mine, "hexproof") {
		t.Error("my own creature lost hexproof")
	}
}
