package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c020_test.go — gap batch c020 (S82 OLD, #5578, #5579, #5580). Every
// card is the real catalog entry played through the engine.

const (
	c020Riders    = "9df318b9-16c6-42f1-9f81-6f73ca01e5c1"
	c020Swell     = "60033841-71c7-4370-a2bc-e570a5c100ea"
	c020Echoes    = "3abd345a-69a5-486e-ada9-dd1ca0decc28"
	c020Avatar    = "3f806353-592e-431c-a7dd-a4c64034f94d"
	c020Bolt      = "13f63b98-40b0-499b-bb5d-640b95a6ea1c"
	c020Kilnmouth = "5cb73cd3-2cd2-45e2-a593-a498a73b2cf5"
	c020Commando  = "c92f1d40-0441-4ede-9363-78821ff15f88"
	c020Marauder  = "8ba0e831-054a-4e01-92ed-2845bd2fa12f"
	c020Skullcage = "a96387fb-ff10-4299-8f42-aa61da693d07"
)

func TestS82OldC020EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		c020Riders: "Stormfront Riders", c020Swell: "Swell of Courage", c020Echoes: "Haunting Echoes",
		c020Avatar: "Avatar of Discord", c020Bolt: "Branching Bolt", c020Kilnmouth: "Kilnmouth Dragon",
		c020Commando: "Skirk Commando", c020Marauder: "Skirk Marauder", c020Skullcage: "Skullcage",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func c020Pick(t *testing.T, g *game.Game, me *game.Player, ids ...uuid.UUID) {
	t.Helper()
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if p == nil {
		t.Fatal("no own-permanents prompt")
	}
	if err := g.ResolveOwnPermanents(p.ID, me.ID, ids); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
}

func TestS82OldC020StormfrontRidersReturnsTwoCreaturesAndMakesATokenForEach(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	riders := effectstest.CastWithCost(t, g, "Stormfront Riders", "Creature — Human Soldier", "{4}{W}", c020Riders)
	effectstest.PassPriorityAroundTable(t, g)
	c020Pick(t, g, me, riders, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(riders) || g.Battlefield.Contains(bear) {
		t.Error("the Riders and the Bear should both have returned")
	}
	if !me.Hand.Contains(riders) || !me.Hand.Contains(bear) {
		t.Error("the two creatures are not in their owner's hand")
	}
	if !g.Battlefield.Contains(elf) {
		t.Error("a creature that was not chosen was returned")
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Soldier"); n != 2 {
		t.Errorf("%d Soldier tokens, want 2 (one per creature returned, the Riders included)", n)
	}
}

func TestS82OldC020StormfrontRidersWithNoOtherCreatureReturnsItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	riders := effectstest.CastWithCost(t, g, "Stormfront Riders", "Creature — Human Soldier", "{4}{W}", c020Riders)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID); p != nil {
		c020Pick(t, g, me, riders)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(riders) || !me.Hand.Contains(riders) {
		t.Error("with only itself to return, the Riders did not return")
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Soldier"); n != 1 {
		t.Errorf("%d Soldier tokens, want 1", n)
	}
}

func TestS82OldC020StormfrontRidersMakesATokenWhenAnotherCreatureIsReturnedLater(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Stormfront Riders", "Creature — Human Soldier", c020Riders, 4, 3)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	stolen := effectstest.B12Creature(g, opp.ID, "Stolen", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), stolen, me.ID, game.IndefiniteDuration(), "test — steal the Bear")
	})
	bounce := func(id uuid.UUID) {
		g.WithWriteLock(func() {
			if err := g.BounceToHandForEffect(id); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	bounce(theirs)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Soldier"); n != 0 {
		t.Errorf("an opponent's creature returned to its owner's hand made %d tokens, want 0", n)
	}
	bounce(stolen)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Soldier"); n != 0 {
		t.Errorf("a creature you control but do not own went to its owner's hand and made %d tokens, want 0", n)
	}
	bounce(mine)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Soldier"); n != 1 {
		t.Errorf("%d Soldier tokens after bouncing my creature, want 1", n)
	}
}

func TestS82OldC020SwellOfCourageGivesYourCreaturesPlusTwoPlusTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.CastAt(t, g, "Swell of Courage", "Instant", c020Swell)
	if p, th := effectstest.EffectivePower(t, g, mine), effectstest.EffectiveToughness(t, g, mine); p != 4 || th != 4 {
		t.Errorf("my creature is %d/%d, want 4/4", p, th)
	}
	if p, th := effectstest.EffectivePower(t, g, theirs), effectstest.EffectiveToughness(t, g, theirs); p != 2 || th != 2 {
		t.Errorf("their creature is %d/%d, want 2/2", p, th)
	}
}

func TestS82OldC020SwellOfCourageReinforcesForXFromTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	card := effectstest.B13HandCard(me, "Swell of Courage", "Instant", c020Swell)
	effectstest.ApaMana(me, "W", "W", "C", "C")
	effectstest.ApaActivate(t, g, me, card, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.CardTargets(bear)})
	if got := effectstest.CountersOn(g, bear, game.CounterPlusOne); got != 2 {
		t.Errorf("reinforce X=2 put %d counters, want 2", got)
	}
	if effectstest.B12ZoneOf(g, card) != game.ZoneGraveyard {
		t.Error("the card was not discarded to pay for reinforce")
	}
}

func TestS82OldC020HauntingEchoesExilesTheGraveyardAndTheNamesFromTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gy := func(name, typeLine string) uuid.UUID {
		id := uuid.New()
		opp.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: opp.ID, Controller: opp.ID})
		return id
	}
	a := gy("Divination", "Sorcery")
	b := gy("Opt", "Instant")
	forest := gy("Forest", "Basic Land — Forest")
	snow := gy("Snow-Covered Forest", "Basic Snow Land — Forest")
	lib := func(name, typeLine string) uuid.UUID {
		id := uuid.New()
		opp.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: opp.ID, Controller: opp.ID})
		return id
	}
	libA1, libA2 := lib("Divination", "Sorcery"), lib("Divination", "Sorcery")
	libB := lib("Opt", "Instant")
	libForest := lib("Forest", "Basic Land — Forest")
	libOther := lib("Counterspell", "Instant")
	effectstest.CastAt(t, g, "Haunting Echoes", "Sorcery", c020Echoes, effectstest.PbPlayer(opp.ID))
	for _, id := range []uuid.UUID{a, b} {
		if !g.Exile.Contains(id) {
			t.Error("a nonbasic graveyard card was not exiled")
		}
	}
	if g.Exile.Contains(forest) || !opp.Graveyard.Contains(forest) {
		t.Error("a basic land card was exiled from the graveyard")
	}
	if g.Exile.Contains(snow) || !opp.Graveyard.Contains(snow) {
		t.Error("a snow-covered basic land card is a basic land card and should have stayed")
	}
	if effectstest.SearchChoiceFor(g, me.ID) == nil {
		t.Fatal("no library search prompt")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, libA1, libA2, libB)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"first Divination": libA1, "second Divination": libA2, "Opt": libB} {
		if !g.Exile.Contains(id) {
			t.Errorf("the library's %s was not exiled", name)
		}
	}
	if g.Exile.Contains(libForest) || g.Exile.Contains(libOther) {
		t.Error("a card whose name was not exiled was taken from the library")
	}
}

func TestS82OldC020AvatarOfDiscordIsSacrificedUnlessYouDiscardTwoCards(t *testing.T) {
	for _, tc := range []struct {
		name    string
		hand    int
		discard bool
		kept    bool
	}{{"discard two", 3, true, true}, {"decline", 3, false, false}, {"only one card in hand", 1, false, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		g.WithWriteLock(func() { me.Hand.Cards = nil })
		var cards []uuid.UUID
		for i := 0; i < tc.hand; i++ {
			cards = append(cards, effectstest.B13HandCard(me, "Spare", "Sorcery", ""))
		}
		avatar := effectstest.CastWithCost(t, g, "Avatar of Discord", "Creature — Avatar", "{B/R}{B/R}{B/R}", c020Avatar)
		effectstest.PassPriorityAroundTable(t, g)
		{
			c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePayUnless, me.ID)
			if c == nil {
				t.Fatalf("%s: no discard-or-sacrifice prompt", tc.name)
			}
			if tc.discard {
				if err := g.ResolvePayUnlessWithCards(c.ID, me.ID, true, []uuid.UUID{cards[0], cards[1]}); err != nil {
					t.Fatalf("pay by discarding two: %v", err)
				}
			} else if err := g.ResolvePayUnless(c.ID, me.ID, false); err != nil {
				t.Fatalf("decline: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		if got := g.Battlefield.Contains(avatar); got != tc.kept {
			t.Errorf("%s: the Avatar on the battlefield = %v, want %v", tc.name, got, tc.kept)
		}
		wantHand := tc.hand
		if tc.discard {
			wantHand -= 2
		}
		if got := me.Hand.Size(); got != wantHand {
			t.Errorf("%s: hand size %d, want %d (never one card on its own)", tc.name, got, wantHand)
		}
	}
}

func TestS82OldC020BranchingBoltDealsThreeToAFlyerAndToANonflyer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	_ = me
	flyer := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 3, Keywords: []string{"flying"}})
	ground := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	other := effectstest.B12Creature(g, opp.ID, "Spare", "Creature — Bear", 2, 3)
	effectstest.B02cCastModalSpell(t, g, "Branching Bolt", "Instant", c020Bolt, []int{0, 1}, effectstest.CardTargets(flyer, ground))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(flyer) || g.Battlefield.Contains(ground) {
		t.Error("a 3-toughness target survived 3 damage")
	}
	if !g.Battlefield.Contains(other) {
		t.Error("an untargeted creature died")
	}
}

func TestS82OldC020BranchingBoltRefusesAFlyerForTheGroundBullet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	flyer := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 3, Keywords: []string{"flying"}})
	ground := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.HandCardFull(me, "Branching Bolt", "Instant", "", c020Bolt, nil)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTargets(flyer)}); err == nil {
		t.Fatal("the without-flying bullet accepted a flyer")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Modes: []int{0}, Targets: effectstest.CardTargets(ground)}); err == nil {
		t.Fatal("the flying bullet accepted a creature without flying")
	}
	// One bullet alone is allowed.
	effectstest.B02cCastModalSpell(t, g, "Branching Bolt", "Instant", c020Bolt, []int{1}, effectstest.CardTargets(ground))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ground) || !g.Battlefield.Contains(flyer) {
		t.Error("the single bullet did not kill only the ground creature")
	}
}

func c020Dragon(t *testing.T, reveal int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	var dragons []uuid.UUID
	for _, n := range []string{"Dragon A", "Dragon B"} {
		dragons = append(dragons, effectstest.HandCard(me, n, "Creature — Dragon"))
	}
	effectstest.HandCard(me, "Not a Dragon", "Creature — Bear")
	id := effectstest.CastWithCost(t, g, "Kilnmouth Dragon", "Creature — Dragon", "{5}{R}{R}", c020Kilnmouth)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EntryRevealChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no amplify reveal prompt")
	}
	for _, id := range c.ChooseCards {
		if !(id == dragons[0] || id == dragons[1]) {
			t.Error("a card that is not a Dragon was offered to reveal")
		}
	}
	effectstest.AnswerEntryReveal(t, g, me.ID, dragons[:reveal]...)
	effectstest.PassPriorityAroundTable(t, g)
	for _, d := range dragons {
		if !me.Hand.Contains(d) {
			t.Error("a revealed Dragon card left the hand")
		}
	}
	return g, id
}

func TestS82OldC020KilnmouthDragonAmplifiesThreePerRevealedDragon(t *testing.T) {
	for reveal, want := range map[int]int{0: 0, 1: 3, 2: 6} {
		g, id := c020Dragon(t, reveal)
		if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != want {
			t.Errorf("revealing %d Dragons: %d counters, want %d", reveal, got, want)
		}
	}
}

func TestS82OldC020KilnmouthDragonTapsToDealDamageEqualToItsCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dragon := effectstest.PushCatalogPermanent(g, me.ID, "Kilnmouth Dragon", "Creature — Dragon", c020Kilnmouth, false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, dragon, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}}); err != nil {
		t.Fatalf("activation with no counters: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != 40 {
		t.Errorf("a Dragon with no counters dealt %d damage", 40-got)
	}
	effectstest.UntapForTest(g, dragon)
	effectstest.PutCounters(t, g, dragon, game.CounterPlusOne, 4)
	effectstest.B16Activate(t, g, me.ID, dragon, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PbPlayer(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != 36 {
		t.Errorf("life %d, want 36 (4 damage, one per counter)", got)
	}
	if flying := effectstest.HasEffectiveKeyword(t, g, dragon, "flying"); !flying {
		t.Error("Kilnmouth Dragon lost flying")
	}
}

func TestS82OldC020SkirkCommandoMayDealTwoToACreatureThePlayerControls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	commando := effectstest.B12Push(g, me.ID, "Skirk Commando", "Creature — Goblin", c020Commando, 2, 1)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	bystander := effectstest.B12Creature(g, g.Seats[2].ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.DealCombatDamageToPlayer(g, commando, opp.ID, 2)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if effectstest.HasID(p.PickTargetCards, bystander) {
		t.Error("a creature another player controls was offered")
	}
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the 2/2 survived 2 damage")
	}
	if !g.Battlefield.Contains(bystander) {
		t.Error("the bystander died")
	}
}

func TestS82OldC020SkirkMarauderAndCommandoMorphForThreeAndTurnUpForTwoR(t *testing.T) {
	for _, tc := range []struct{ name, oracle string }{
		{"Skirk Marauder", c020Marauder}, {"Skirk Commando", c020Commando},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok {
			t.Fatalf("%s is not registered", tc.name)
		}
		found := false
		for _, ac := range spec.AlternativeCosts {
			if ac.Key == "morph" && ac.FaceDown != nil && ac.FaceDown.FaceUpCost == "{2}{R}" && ac.ManaCost == "{3}" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s has no Morph {2}{R}", tc.name)
		}
	}
}

func TestS82OldC020SkirkMarauderDealsTwoWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Skirk Marauder", TypeLine: "Creature — Goblin", ManaCost: "{1}{R}", OracleID: c020Marauder,
			Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	effectstest.ApaMana(me, "C", "C", "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AlternativeCost: "morph"}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.EffectivePower(t, g, id) != 2 || effectstest.HasEffectiveKeyword(t, g, id, "flying") {
		t.Error("the face-down creature is not a plain 2/2")
	}
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.MkmB1TurnFaceUp(t, g, me, id, "R", "C", "C")
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("life %d, want %d", got, life-2)
	}
}

func TestS82OldC020SkullcageHurtsAnOpponentUnlessThreeOrFourCardsInHand(t *testing.T) {
	for hand, wantDamage := range map[int]int{0: 2, 2: 2, 3: 0, 4: 0, 5: 2, 7: 2} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Skullcage", "Artifact", c020Skullcage, 0, 0)
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		g.WithWriteLock(func() { opp.Hand.Cards = nil })
		for i := 0; i < hand; i++ {
			effectstest.B13HandCard(opp, "Card", "Sorcery", "")
		}
		before := effectstest.LifeOf(g, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if got := before - effectstest.LifeOf(g, opp.ID); got != wantDamage {
			t.Errorf("hand %d: %d damage, want %d", hand, got, wantDamage)
		}
	}
}

func TestS82OldC020SkullcageDoesNothingOnYourOwnUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Skullcage", "Artifact", c020Skullcage, 0, 0)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	before := effectstest.LifeOf(g, me.ID)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != before {
		t.Errorf("the controller took %d damage on their own upkeep", before-got)
	}
}
