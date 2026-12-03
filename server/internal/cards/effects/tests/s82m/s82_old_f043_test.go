package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f043 (#6479). Every test plays the real catalog entry through the engine.

const (
	f043Swarm    = "fc589ca1-a523-41f5-9de8-07938c6c24dd"
	f043Taiga    = "905925ed-2faa-4423-a273-e59edcd98b92"
	f043Beholder = "e6b5bf57-f03d-475c-874f-d6529c9aaf06"
	f043Unicycle = "40cabb8b-d9bd-40ba-9624-c4526bf0f888"
	f043WasteLd  = "b19fdaa8-5063-4b87-8ad3-5581cc54e226"
)

func TestF043CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f043Swarm: "Swarm of Locus", f043Taiga: "Taiga Stadium", f043Beholder: "Underdark Beholder",
		f043Unicycle: "Unicycle", f043WasteLd: "Waste Land",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f043Attack(t *testing.T, g *game.Game, attacker uuid.UUID) {
	t.Helper()
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
}

func TestF043SwarmOfLocusGetsPlusOnePerLocusYouControlWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	swarm := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Swarm of Locus",
		TypeLine: "Creature — Insect Locus", OracleID: f043Swarm, Keywords: []string{"flying"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.B12Creature(g, me.ID, "Other Locus", "Creature — Locus", 1, 1)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Their Locus", "Creature — Locus", 1, 1)
	f043Attack(t, g, swarm)
	effectstest.PassPriorityAroundTable(t, g)
	if p, to := effectstest.EffectivePTOf(t, g, swarm); p != 3 || to != 1 {
		t.Errorf("Swarm of Locus is %d/%d, want 3/1 (itself and one other Locus of mine)", p, to)
	}
}

func TestF043TaigaStadiumEntersTappedUnlessYouControlAWhiteBlueOrBlackPermanent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		colors []string
		tapped bool
	}{{"nothing", nil, true}, {"a red permanent", []string{"R"}, true}, {"a white permanent", []string{"W"}, false},
		{"a blue permanent", []string{"U"}, false}, {"a black permanent", []string{"B"}, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			if tc.colors != nil {
				effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Thing",
					TypeLine: "Creature — Bear", Colors: tc.colors, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
			}
			land := effectstest.EnterFromHand(t, g, me.ID, "Taiga Stadium", "Land", f043Taiga)
			if got := effectstest.PermanentTapped(g, land); got != tc.tapped {
				t.Errorf("tapped = %v, want %v", got, tc.tapped)
			}
		})
	}
}

func TestF043TaigaStadiumIgnoresAnOpponentsPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Theirs",
		TypeLine: "Creature — Bear", Colors: []string{"W"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	land := effectstest.EnterFromHand(t, g, me.ID, "Taiga Stadium", "Land", f043Taiga)
	if !effectstest.PermanentTapped(g, land) {
		t.Error("an opponent's white permanent let it enter untapped")
	}
}

func TestF043TaigaStadiumTapsForRedOrGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, c := range []string{"R", "G"} {
		land := effectstest.B12Push(g, me.ID, "Taiga Stadium", "Land", f043Taiga, 0, 0)
		effectstest.AdvanceToMain(t, g)
		if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{c}}); err != nil {
			t.Fatalf("tap for {%s}: %v", c, err)
		}
	}
	if err := g.ActivateManaAbility(me.ID, effectstest.B12Push(g, me.ID, "Taiga Stadium", "Land", f043Taiga, 0, 0), 0,
		game.ManaAbilityParams{Colors: []string{"U"}}); err == nil {
		t.Error("tapped for {U}")
	}
}

func TestF043WasteLandDestroysANonbasicLandAndItsControllerGetsAWastes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	waste := effectstest.B12Push(g, me.ID, "Waste Land", "Land", f043WasteLd, 0, 0)
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Dual", TypeLine: "Land — Forest Island", Owner: opp.ID, Controller: opp.ID})
	basic := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, waste, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(basic)}); err == nil {
		t.Fatal("Waste Land targeted a basic land")
	}
	effectstest.B16Activate(t, g, me.ID, waste, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(theirs)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, theirs) {
		t.Error("the nonbasic land survived")
	}
	if effectstest.BattlefieldHas(g, waste) {
		t.Error("Waste Land was not sacrificed")
	}
	if n, _ := effectstest.CountTokensNamed(g, opp.ID, "Wastes"); n != 1 {
		t.Fatalf("the land's controller has %d Wastes tokens, want 1", n)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Wastes"); n != 0 {
		t.Errorf("the destroyer got %d Wastes tokens", n)
	}
	wastes := effectstest.FindBattlefieldByName(g, "Wastes")
	if err := g.ActivateManaAbility(opp.ID, wastes, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap Wastes: %v", err)
	}
	if opp.ManaPool.Total() != 1 {
		t.Errorf("pool %+v, want one {C}", opp.ManaPool)
	}
}

func TestF043UnicycleEquipsAndGrantsFirstStrikeAndHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	uni := effectstest.B12Push(g, me.ID, "Unicycle", "Artifact — Equipment Vehicle", f043Unicycle, 3, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.StrictEquip(t, g, me.ID, uni, bear, "{C}"); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"first strike", "haste"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, kw) {
			t.Errorf("the equipped creature lacks %s", kw)
		}
	}
}

func TestF043UnicycleCrewsIntoAFirstStrikeHasteCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	uni := effectstest.B12Push(g, me.ID, "Unicycle", "Artifact — Equipment Vehicle", f043Unicycle, 3, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, uni, 1, game.ActivateAbilityParams{CrewIDs: []uuid.UUID{bear}}); err != nil {
		t.Fatalf("crew: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"first strike", "haste"} {
		if !effectstest.HasEffectiveKeyword(t, g, uni, kw) {
			t.Errorf("the crewed Unicycle lacks %s", kw)
		}
	}
	if p, to := effectstest.EffectivePTOf(t, g, uni); p != 3 || to != 1 {
		t.Errorf("the crewed Unicycle is %d/%d, want 3/1", p, to)
	}
}

func f043CastBeholder(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	return effectstest.EnterFromHand(t, g, g.Seats[0].ID, "Underdark Beholder", "Creature — Beholder", f043Beholder)
}

func TestF043UnderdarkBeholderEntersWithTenEyestalksAndLosesThemInsteadOfTakingDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	b := f043CastBeholder(t, g)
	if got := effectstest.CounterCount(g, b, effects.OldF043EyestalkCounter); got != 10 {
		t.Fatalf("entered with %d eyestalk counters, want 10", got)
	}
	src := effectstest.B12Creature(g, g.Seats[1].ID, "Hitter", "Creature — Bear", 3, 3)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(src, b, 4); err != nil {
			t.Errorf("damage: %v", err)
		}
	})
	if got := effectstest.CounterCount(g, b, effects.OldF043EyestalkCounter); got != 6 {
		t.Errorf("%d eyestalk counters after 4 damage, want 6", got)
	}
	if c := effectstest.E2Card(t, g, b); c.DamageMarked != 0 {
		t.Errorf("%d damage was marked on the Beholder; the damage should have been replaced", c.DamageMarked)
	}
}

func TestF043UnderdarkBeholderIsSacrificedWhenItCantRemoveThatMany(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	b := f043CastBeholder(t, g)
	src := effectstest.B12Creature(g, g.Seats[1].ID, "Hitter", "Creature — Bear", 3, 3)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, b, 8) })
	g.RunStateChecksForTest()
	if got := effectstest.CounterCount(g, b, effects.OldF043EyestalkCounter); got != 2 {
		t.Fatalf("%d eyestalk counters after 8 damage, want 2", got)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, b, 3) })
	g.RunStateChecksForTest()
	if effectstest.BattlefieldHas(g, b) {
		t.Error("the Beholder survived damage greater than its eyestalk counters")
	}
	if !g.Seats[0].Graveyard.Contains(b) {
		t.Error("the sacrificed Beholder is not in the graveyard")
	}
}

func TestF043UnderdarkBeholderAttackRevealsToACheapEnoughSpellAndMayCastIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	// Three eyestalk counters: only a spell with mana value 0, 1 or 2 qualifies.
	b := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Underdark Beholder",
		TypeLine: "Creature — Beholder", OracleID: f043Beholder, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{effects.OldF043EyestalkCounter: 3}})
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Land", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Big Sorcery", TypeLine: "Sorcery", ManaCost: "{3}{R}"},
		game.Card{Name: "Cheap Instant", TypeLine: "Instant", ManaCost: "{1}{R}"},
		game.Card{Name: "Deep Card", TypeLine: "Creature — Bear"},
	)
	f043Attack(t, g, b)
	effectstest.PassPriorityAroundTable(t, g)
	offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast)
	if offer == nil {
		t.Fatal("no free-cast offer after the attack trigger")
	}
	if len(offer.DiscardOptions) != 1 || offer.DiscardOptions[0] != ids[2] {
		t.Fatalf("offered %v, want only the cheap instant %v (mana value 2 < 3 counters; the sorcery costs 4)", offer.DiscardOptions, ids[2])
	}
	effectstest.AnswerKeywordCast(t, g, offer, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(ids[2]) {
		t.Error("the free instant did not resolve into the graveyard")
	}
	if me.Library.Size() == 0 {
		t.Error("the library is empty after the shuffle")
	}
}

func TestF043UnderdarkBeholderAttackWithNoCounterLeftFindsNothingToCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	b := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Underdark Beholder",
		TypeLine: "Creature — Beholder", OracleID: f043Beholder, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Free Spell", TypeLine: "Instant", ManaCost: ""},
		game.Card{Name: "Deep Card", TypeLine: "Creature — Bear"},
	)
	f043Attack(t, g, b)
	effectstest.PassPriorityAroundTable(t, g)
	if offer := effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast); offer != nil {
		t.Errorf("offered a free cast with no eyestalk counters: %+v", offer)
	}
}
