package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestGuffaSliceCompleteness(t *testing.T) {
	for _, oracle := range []string{effectstest.GuffaChandraOracle, effectstest.GuffaGuffOracle, effectstest.GuffaFogBankOracle, effectstest.GuffaBeaconOracle,
		effectstest.GuffaShakuOracle, effectstest.GuffaDistrictOracle, effectstest.GuffaOathOracle, effectstest.GuffaTezzeretOracle, effectstest.GuffaSemestersOracle} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %v with caveats %v, want full with none", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	// Ajani Steadfast is Full since #4192 (ajani_steadfast_emblem_test.go),
	// Semester's End since #4193 (semesters_end_test.go).
}

// guffaCastWalker casts a planeswalker with printed loyalty from the
// active player's hand and resolves it.
func guffaCastWalker(t *testing.T, g *game.Game, name string, loyalty int) uuid.UUID {
	t.Helper()
	active := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	active.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: loyalty, Owner: active.ID, Controller: active.ID,
	})
	if err := g.CastSpell(active.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.InstanceID
		}
	}
	t.Fatalf("%s did not reach the battlefield", name)
	return uuid.Nil
}

func guffaDamage(g *game.Game, id uuid.UUID) int {
	c, _ := effectstest.BattlefieldCard(g, id)
	return c.DamageMarked
}

// --- Fog Bank -------------------------------------------------------

func TestGuffaFogBankPreventsCombatDamageToAndByIt(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	fog := effectstest.PushCatalogPermanent(g, me.ID, "Fog Bank", "Creature — Wall", effectstest.GuffaFogBankOracle, false)
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)

	if err := g.MarkCombatDamage(bear, fog, 2); err != nil {
		t.Fatalf("MarkCombatDamage: %v", err)
	}
	if got := guffaDamage(g, fog); got != 0 {
		t.Errorf("Fog Bank took %d combat damage, want 0", got)
	}
	if err := g.MarkCombatDamage(fog, bear, 1); err != nil {
		t.Fatalf("MarkCombatDamage: %v", err)
	}
	if got := guffaDamage(g, bear); got != 0 {
		t.Errorf("Fog Bank dealt %d combat damage, want 0", got)
	}
	// Noncombat damage is not touched.
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(bear, fog, 1) })
	if got := guffaDamage(g, fog); got != 1 {
		t.Errorf("Fog Bank took %d noncombat damage, want 1", got)
	}
}

// --- Honor-Worn Shaku -----------------------------------------------

func TestGuffaShakuUntapsByTappingALegendaryPermanent(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	shaku := effectstest.PushCatalogPermanent(g, me.ID, "Honor-Worn Shaku", "Artifact", effectstest.GuffaShakuOracle, false)
	plain := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	legend := effectstest.PushCatalogPermanent(g, me.ID, "Legend", "Legendary Creature — Human", "", true)
	if err := g.ActivateManaAbility(me.ID, shaku, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the Shaku for mana: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, shaku, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{plain}}); err == nil {
		t.Fatal("a nonlegendary creature paid the untap")
	}
	// A summoning-sick legend pays it: the cost is not {T}.
	effectstest.B16Activate(t, g, me.ID, shaku, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{legend}})
	if !effectstest.B16Tapped(t, g, legend) {
		t.Error("the legend did not tap for the cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, shaku) {
		t.Error("the Shaku is still tapped")
	}
}

// --- Mobilized District ---------------------------------------------

func TestGuffaDistrictCostsLessForLegendaryCreaturesAndPlaneswalkers(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	district := effectstest.PushCatalogPermanent(g, me.ID, "Mobilized District", "Land", effectstest.GuffaDistrictOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Legend", "Legendary Creature — Human", "", false)
	effectstest.PushWalkerForTest(g, me.ID, "Walker", "", 3)
	effectstest.PushCatalogPermanent(g, me.ID, "Relic", "Legendary Artifact", "", false) // neither: no discount
	effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)                              // not legendary: no discount

	effectstest.ApaMana(me, "W")
	if err := g.ActivateCatalogAbility(me.ID, district, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{4} less two paid with one mana")
	}
	effectstest.ApaMana(me, "W")
	effectstest.B16Activate(t, g, me.ID, district, 0, game.ActivateAbilityParams{Strict: true})
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %d after paying {2}, want 0", me.ManaPool.Total())
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EffectiveCardForTest(t, g, district)
	if !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Citizen") {
		t.Errorf("after animating: creature %v, land %v, Citizen %v", c.IsCreature(), c.IsLand(), c.HasSubtype("Citizen"))
	}
	if p, tough := effectstest.EffectivePower(t, g, district), effectstest.EffectiveToughness(t, g, district); p != 3 || tough != 3 {
		t.Errorf("P/T %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, district, "vigilance") {
		t.Error("no vigilance")
	}
}

// --- Gatewatch Beacon -----------------------------------------------

func TestGuffaBeaconMovesALoyaltyCounterOntoAnArrivingWalker(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	beacon := effectstest.CastCatalogSpell(t, g, "Gatewatch Beacon", "Artifact", effectstest.GuffaBeaconOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, beacon); got != 3 {
		t.Fatalf("Beacon entered with %d loyalty counters, want 3", got)
	}
	walker := guffaCastWalker(t, g, "Walker", 3)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, walker); got != 4 {
		t.Errorf("walker loyalty %d, want 4", got)
	}
	if got := effectstest.LoyaltyOf(g, beacon); got != 2 {
		t.Errorf("Beacon loyalty %d, want 2", got)
	}

	// Declined: nothing moves.
	other := guffaCastWalker(t, g, "Other Walker", 2)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, other); got != 2 {
		t.Errorf("declined: walker loyalty %d, want 2", got)
	}
	if got := effectstest.LoyaltyOf(g, beacon); got != 2 {
		t.Errorf("declined: Beacon loyalty %d, want 2", got)
	}
}

// With no loyalty counters left the Beacon does not trigger (CR 603.4).
func TestGuffaBeaconWithNoCountersDoesNotTrigger(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Gatewatch Beacon", "Artifact", effectstest.GuffaBeaconOracle, false)
	walkerID := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: walkerID, Name: "Walker", TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: 3, Owner: me.ID, Controller: me.ID,
	})
	if err := g.CastSpell(me.ID, walkerID, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	for i := 0; i < 16 && effectstest.CountNamed(g, "Walker") == 0; i++ {
		effectstest.PassPriorityOnce(t, g)
	}
	g.RunStateChecksForTest()
	if len(g.StackMeta) != 0 {
		t.Fatalf("%d items on the stack after the walker resolved: an empty Beacon triggered", len(g.StackMeta))
	}
	if c := effectstest.LatestTriggerPrompt(g, me.ID); c != nil {
		t.Fatalf("an empty Beacon asked: %+v", c)
	}
}

// A Beacon emptied while its trigger waits does nothing and asks
// nothing: the intervening "if" is checked again (CR 603.4).
func TestGuffaBeaconEmptiedInResponseAsksNothing(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	beacon := effectstest.CastCatalogSpell(t, g, "Gatewatch Beacon", "Artifact", effectstest.GuffaBeaconOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	active := g.Seats[g.Turn.ActiveSeat]
	walkerID := uuid.New()
	active.Hand.PushTop(game.Card{
		InstanceID: walkerID, Name: "Walker", TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: 3, Owner: active.ID, Controller: active.ID,
	})
	if err := g.CastSpell(active.ID, walkerID, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	// Resolve the walker only; its entry puts the Beacon's trigger on the stack.
	for i := 0; i < 16 && effectstest.CountNamed(g, "Walker") == 0; i++ {
		effectstest.PassPriorityOnce(t, g)
	}
	if effectstest.CountNamed(g, "Walker") != 1 || len(g.StackMeta) == 0 {
		t.Fatalf("walker on battlefield %d, stack %d: want the walker in play and the trigger waiting", effectstest.CountNamed(g, "Walker"), len(g.StackMeta))
	}
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(beacon, game.CounterLoyalty, -3) })
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestTriggerPrompt(g, me.ID); c != nil {
		t.Fatalf("an emptied Beacon asked: %+v", c)
	}
	var walker uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Walker" {
			walker = c.InstanceID
		}
	}
	if got := effectstest.LoyaltyOf(g, walker); got != 3 {
		t.Errorf("walker loyalty %d, want 3", got)
	}
}

// --- Oath of Gideon -------------------------------------------------

func TestGuffaOathMakesTwoKorAlliesAndAddsALoyaltyCounter(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.CastCatalogSpell(t, g, "Oath of Gideon", "Legendary Enchantment", effectstest.GuffaOathOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountNamed(g, "Kor Ally"); n != 2 {
		t.Errorf("%d Kor Ally tokens, want 2", n)
	}
	walker := guffaCastWalker(t, g, "Walker", 3)
	if got := effectstest.LoyaltyOf(g, walker); got != 4 {
		t.Errorf("walker entered with %d loyalty under the Oath, want 4", got)
	}
	_ = me
}

// A walker an effect puts onto the battlefield with loyalty counters
// keeps its printed loyalty too (CR 306.5b, #4193), and the Oath adds
// one, once: 5 printed + 2 + 1. An opponent's walker gets no Oath
// counter: 5 + 2.
func TestGuffaOathAddsToAnEntryWithLoyaltyCounters(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Oath of Gideon", "Legendary Enchantment", effectstest.GuffaOathOracle, false)
	mine := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: mine, Name: "My Walker", TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: 5, Owner: me.ID, Controller: me.ID})
	theirs := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: theirs, Name: "Their Walker", TypeLine: "Legendary Planeswalker — Test",
		StartingLoyalty: 5, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() {
		_ = g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: mine, From: game.ZoneGraveyard}},
			game.ZoneEntryOptions{Controller: me.ID, EntersWithCounters: map[string]int{game.CounterLoyalty: 2}}, game.KeyedTail{})
		_ = g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: theirs, From: game.ZoneGraveyard}},
			game.ZoneEntryOptions{Controller: opp.ID, EntersWithCounters: map[string]int{game.CounterLoyalty: 2}}, game.KeyedTail{})
	})
	for name, want := range map[string]int{"My Walker": 8, "Their Walker": 7} {
		var got int
		for _, c := range g.Battlefield.Cards {
			if c.Name == name {
				got = c.Counters[game.CounterLoyalty]
			}
		}
		if got != want {
			t.Errorf("%s entered with %d loyalty, want %d", name, got, want)
		}
	}
}

// A walker with no printed loyalty that an effect gives loyalty counters
// (Jeska's shape) is not stamped, so the Oath's counter rides the entry's
// own counters: 2 + 1.
func TestGuffaOathAddsToAWalkerWithNoPrintedLoyalty(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Oath of Gideon", "Legendary Enchantment", effectstest.GuffaOathOracle, false)
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Zero Walker", TypeLine: "Legendary Planeswalker — Test",
		Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		_ = g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: id, From: game.ZoneGraveyard}},
			game.ZoneEntryOptions{Controller: me.ID, EntersWithCounters: map[string]int{game.CounterLoyalty: 2}}, game.KeyedTail{})
	})
	if got := effectstest.LoyaltyOf(g, id); got != 3 {
		t.Errorf("Zero Walker entered with %d loyalty, want 3", got)
	}
}

// Oath of Gideon and Semester's End both add a counter to a returning
// walker: 3 printed + 1 + 1.
func TestGuffaOathAndSemestersEndBothAddALoyaltyCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Oath of Gideon", "Legendary Enchantment", effectstest.GuffaOathOracle, false)
	walker := effectstest.SemestersEndWalker(g, me.ID, "Walker", "Legendary Planeswalker — Test", 3, 1, 0, 0)
	effectstest.SemestersEndCast(t, g, walker)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.SemestersEndCard(t, g, "Walker").Counters[game.CounterLoyalty]; got != 5 {
		t.Errorf("Walker returned with %d loyalty under the Oath, want 5", got)
	}
}

// --- Ajani Steadfast ------------------------------------------------

func TestGuffaAjaniPlusOnePumpsAndGrantsKeywords(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	ajani := effectstest.PushWalkerForTest(g, me.ID, "Ajani Steadfast", effectstest.GuffaAjaniOracle, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.B16Activate(t, g, me.ID, ajani, 0, game.ActivateAbilityParams{Targets: effectstest.RoonaCardRef(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("Bear %d/%d, want 3/3", p, tough)
	}
	for _, kw := range []string{"first strike", "vigilance", "lifelink"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, kw) {
			t.Errorf("Bear lacks %s", kw)
		}
	}
	if got := effectstest.LoyaltyOf(g, ajani); got != 5 {
		t.Errorf("Ajani loyalty %d, want 5", got)
	}
}

func TestGuffaAjaniMinusTwoCountersCreaturesAndOtherWalkers(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	ajani := effectstest.PushWalkerForTest(g, me.ID, "Ajani Steadfast", effectstest.GuffaAjaniOracle, 4)
	other := effectstest.PushWalkerForTest(g, me.ID, "Other Walker", "", 3)
	theirWalker := effectstest.PushWalkerForTest(g, opp.ID, "Their Walker", "", 3)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirBear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.B16Activate(t, g, me.ID, ajani, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, ajani); got != 2 {
		t.Errorf("Ajani loyalty %d after −2, want 2 (no counter on himself)", got)
	}
	if got := effectstest.LoyaltyOf(g, other); got != 4 {
		t.Errorf("other walker loyalty %d, want 4", got)
	}
	if got := effectstest.LoyaltyOf(g, theirWalker); got != 3 {
		t.Errorf("opponent's walker loyalty %d, want 3", got)
	}
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("Bear has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
	}
	if c, _ := effectstest.BattlefieldCard(g, theirBear); c.Counters[game.CounterPlusOne] != 0 {
		t.Error("an opponent's creature got a counter")
	}
}

// --- Tezzeret the Seeker --------------------------------------------

func TestGuffaTezzeretUntapsTwoArtifacts(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	tez := effectstest.PushWalkerForTest(g, me.ID, "Tezzeret the Seeker", effectstest.GuffaTezzeretOracle, 4)
	a := effectstest.PushCatalogPermanent(g, me.ID, "Rock A", "Artifact", "", false)
	b := effectstest.PushCatalogPermanent(g, me.ID, "Rock B", "Artifact", "", false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{a, b, bear} {
			_ = g.TapTargetForEffect(id)
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, tez, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("+1 targeted a creature that is not an artifact")
	}
	effectstest.B16Activate(t, g, me.ID, tez, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, a) || effectstest.B16Tapped(t, g, b) {
		t.Error("an artifact is still tapped")
	}
}

func TestGuffaTezzeretMinusXFindsAnArtifactOfManaValueXOrLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	tez := effectstest.PushWalkerForTest(g, me.ID, "Tezzeret the Seeker", effectstest.GuffaTezzeretOracle, 4)
	small := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Small Rock", TypeLine: "Artifact", ManaCost: "{2}"})
	big := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{3}"})
	bear := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}"})
	effectstest.AdvanceToMainOf(t, g, seat)
	effectstest.B16Activate(t, g, me.ID, tez, 1, game.ActivateAbilityParams{XValue: 2})
	if got := effectstest.LoyaltyOf(g, tez); got != 2 {
		t.Errorf("loyalty after −2 = %d, want 2", got)
	}
	from := len(g.Events)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, small); !ok {
		t.Error("the mana value 2 artifact was not put onto the battlefield")
	}
	// "… then shuffle."
	if n, shuffled := effectstest.SearchEventsSince(g, from); n != 1 || !shuffled {
		t.Errorf("%d searches, shuffled %v; want one search and a shuffled library", n, shuffled)
	}
	for _, id := range []uuid.UUID{big, bear} {
		if _, wrong := effectstest.BattlefieldCard(g, id); wrong {
			t.Error("a card over the mana value, or not an artifact, came into play")
		}
	}
}

func TestGuffaTezzeretMinusFiveAnimatesYourArtifacts(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	tez := effectstest.PushWalkerForTest(g, me.ID, "Tezzeret the Seeker", effectstest.GuffaTezzeretOracle, 5)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Their Rock", "Artifact", "", false)
	effectstest.B16Activate(t, g, me.ID, tez, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EffectiveCardForTest(t, g, rock)
	if !c.IsCreature() || !c.IsArtifact() {
		t.Error("Rock is not an artifact creature")
	}
	if p, tough := effectstest.EffectivePower(t, g, rock), effectstest.EffectiveToughness(t, g, rock); p != 5 || tough != 5 {
		t.Errorf("Rock %d/%d, want 5/5", p, tough)
	}
	if effectstest.EffectiveCardForTest(t, g, theirs).IsCreature() {
		t.Error("an opponent's artifact was animated")
	}
	// One that arrives later is not (CR 611.2c).
	late := effectstest.PushCatalogPermanent(g, me.ID, "Late Rock", "Artifact", "", false)
	if effectstest.EffectiveCardForTest(t, g, late).IsCreature() {
		t.Error("an artifact that arrived afterwards was animated")
	}
}

// --- Commodore Guff -------------------------------------------------

func TestGuffaGuffPlusOneMakesAWizardWhoseManaCastsOnlyPlaneswalkers(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	guff := effectstest.PushWalkerForTest(g, me.ID, "Commodore Guff", effectstest.GuffaGuffOracle, 5)
	effectstest.B16Activate(t, g, me.ID, guff, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	var wizard game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wizard" {
			wizard = c
		}
	}
	if wizard.InstanceID == uuid.Nil {
		t.Fatal("no Wizard token")
	}
	if !wizard.IsToken() || wizard.Power != 1 || wizard.Toughness != 1 || len(wizard.Colors) != 1 || wizard.Colors[0] != "R" {
		t.Errorf("Wizard is %+v, want a 1/1 red token", wizard)
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == wizard.InstanceID {
			g.Battlefield.Cards[i].SummonedThisTurn = false
		}
	}
	if err := g.ActivateManaAbility(me.ID, wizard.InstanceID, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the Wizard for mana: %v", err)
	}
	bear := effectstest.HandSpell(me, "Red Creature", "Creature — Bear", "{R}")
	effectstest.RefusedForMana(t, g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}), "the Wizard's mana for a creature spell")
	walker := effectstest.HandSpell(me, "Red Walker", "Legendary Planeswalker — Test", "{R}")
	if err := g.CastSpell(me.ID, walker, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("the Wizard's {R} for a planeswalker spell: %v", err)
	}
}

func TestGuffaGuffMinusThreeDrawsAndBurnsByPlaneswalkerCount(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	guff := effectstest.PushWalkerForTest(g, me.ID, "Commodore Guff", effectstest.GuffaGuffOracle, 5)
	effectstest.PushWalkerForTest(g, me.ID, "Other Walker", "", 3)
	for i := 0; i < 3; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Card", TypeLine: "Instant"})
	}
	hand := me.Hand.Size()
	life := effectstest.LifeOfOpponents(g)
	effectstest.B16Activate(t, g, me.ID, guff, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
	for i, l := range effectstest.LifeOfOpponents(g) {
		if life[i]-l != 2 {
			t.Errorf("opponent %d lost %d life, want 2", i, life[i]-l)
		}
	}
}

func TestGuffaGuffEndStepPutsALoyaltyCounterOnAnotherWalker(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	guff := effectstest.PushWalkerForTest(g, me.ID, "Commodore Guff", effectstest.GuffaGuffOracle, 5)
	other := effectstest.PushWalkerForTest(g, me.ID, "Other Walker", "", 3)
	effectstest.AdvanceToEndStepOf(t, g, g.Turn.ActiveSeat)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if effectstest.HasID(p.PickTargetCards, guff) {
			t.Error("Guff is offered as his own target")
		}
		effectstest.PickCard(t, g, me.ID, other)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, other); got != 4 {
		t.Errorf("other walker loyalty %d, want 4", got)
	}
	if got := effectstest.LoyaltyOf(g, guff); got != 5 {
		t.Errorf("Guff loyalty %d, want 5", got)
	}
}

// --- Chandra, Legacy of Fire ----------------------------------------

func TestGuffaChandraPlusOneAddsRedPerWalker(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	chandra := effectstest.PushWalkerForTest(g, me.ID, "Chandra, Legacy of Fire", effectstest.GuffaChandraOracle, 3)
	effectstest.PushWalkerForTest(g, me.ID, "Other Walker", "", 3)
	effectstest.PushWalkerForTest(g, me.ID, "Third Walker", "", 3)
	effectstest.B16Activate(t, g, me.ID, chandra, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.ManaPool.Total(); got != 3 {
		t.Errorf("pool %d, want {R}{R}{R}", got)
	}
}

func TestGuffaChandraEndStepBurnsEachOpponent(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushWalkerForTest(g, me.ID, "Chandra, Legacy of Fire", effectstest.GuffaChandraOracle, 3)
	effectstest.PushWalkerForTest(g, me.ID, "Other Walker", "", 3)
	life := effectstest.LifeOfOpponents(g)
	effectstest.AdvanceToEndStepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	for i, l := range effectstest.LifeOfOpponents(g) {
		if life[i]-l != 2 {
			t.Errorf("opponent %d lost %d life, want 2", i, life[i]-l)
		}
	}
}

func TestGuffaChandraZeroRemovesCountersAndExilesThatMany(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	chandra := effectstest.PushWalkerForTest(g, me.ID, "Chandra, Legacy of Fire", effectstest.GuffaChandraOracle, 3)
	other := effectstest.PushWalkerForTest(g, me.ID, "Other Walker", "", 3)
	theirs := effectstest.PushWalkerForTest(g, opp.ID, "Their Walker", "", 3)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	for i := 0; i < 4; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Card", TypeLine: "Instant"})
	}
	library := me.Library.Size()
	effectstest.B16Activate(t, g, me.ID, chandra, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no choose-cards prompt: %+v", g.PendingChoices)
	}
	for _, id := range []uuid.UUID{chandra, other} {
		if !effectstest.HasID(c.ChooseCards, id) {
			t.Errorf("%s is not offered", id)
		}
	}
	for _, id := range []uuid.UUID{theirs, bear} {
		if effectstest.HasID(c.ChooseCards, id) {
			t.Errorf("%s is offered (an opponent's, or no loyalty counter)", id)
		}
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{chandra, other}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if got := effectstest.LoyaltyOf(g, chandra); got != 2 {
		t.Errorf("Chandra loyalty %d, want 2", got)
	}
	if got := effectstest.LoyaltyOf(g, other); got != 2 {
		t.Errorf("other walker loyalty %d, want 2", got)
	}
	if got := library - me.Library.Size(); got != 2 {
		t.Errorf("exiled %d from the library, want 2", got)
	}
}
