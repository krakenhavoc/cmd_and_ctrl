package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_f090_cards_test.go — gap7 batch f090: Skanos, White Dragon Vassal,
// Stroke of Luck, Uthgardt Fury, Water Weird, Subversive Acolyte, Sarkhan's
// Scorn and Gem Bazaar.

const (
	f090SkanosOracle  = "a5452a30-0661-4631-9620-cf669371a7aa"
	f090StrokeOracle  = "88260cfe-5520-497a-8712-c83ea098a866"
	f090FuryOracle    = "b859b50c-8a72-4cb9-be56-cc5153e3c1a1"
	f090WeirdOracle   = "581dfb53-87e0-4327-9043-b6df4ed3649f"
	f090ScornOracle   = "7b3e354e-0fa3-4ae1-93b5-9ebc29e8b59e"
	f090AcolyteOracle = "df05d9e3-f045-4818-8eae-625e86453741"
	f090BazaarOracle  = "cef33af2-b40d-4c65-9b6b-59c5175ea516"
)

func TestOldF090CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f090SkanosOracle:  "Skanos, White Dragon Vassal",
		f090StrokeOracle:  "Stroke of Luck",
		f090FuryOracle:    "Uthgardt Fury",
		f090WeirdOracle:   "Water Weird",
		f090ScornOracle:   "Sarkhan's Scorn",
		f090AcolyteOracle: "Subversive Acolyte",
		f090BazaarOracle:  "Gem Bazaar",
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

func TestOldF090SkanosWhiteGivesAnotherAttackerLifelinkAndItsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sk := effectstest.B12Push(g, me.ID, "Skanos, White Dragon Vassal", "Legendary Creature — Dragon Ranger", f090SkanosOracle, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, sk, bear)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil || effectstest.HasID(pick.PickTargetCards, sk) {
		t.Fatal("expected a target prompt that does not offer Skanos itself")
	}
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 6 {
		t.Errorf("the Bear has power %d, want 6", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "lifelink") {
		t.Error("the Bear did not gain lifelink")
	}
}

func TestOldF090SarkhansScornDealsDamageEqualToYourTurnsBegun(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 2, 6)
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 2, 3)
	g.WithWriteLock(func() { me.TurnsBegun = 3 })
	effectstest.CastCatalogSpell(t, g, "Sarkhan's Scorn", "Instant", f090ScornOracle, effectstest.CardRefs(small))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, small) {
		t.Error("three damage should have killed the 2/3")
	}
	g.WithWriteLock(func() { me.TurnsBegun = 5 })
	effectstest.CastCatalogSpell(t, g, "Sarkhan's Scorn", "Instant", f090ScornOracle, effectstest.CardRefs(big))
	effectstest.PassPriorityAroundTable(t, g)
	if got, _ := effectstest.BattlefieldCard(g, big); got.DamageMarked != 5 {
		t.Errorf("the 2/6 has %d damage, want 5", got.DamageMarked)
	}
}

func TestOldF090StrokeOfLuckTakesEveryCopyOfTheChosenNameAndBottomsTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	// Pushed bottom-first: the top four are Bolt, Bear, Bolt, Elk (top first).
	elk := effectstest.PushLibraryCard(me, game.Card{Name: "Elk", TypeLine: "Creature — Elk"})
	bolt2 := effectstest.PushLibraryCard(me, game.Card{Name: "Bolt", TypeLine: "Instant"})
	bear := effectstest.PushLibraryCard(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	bolt1 := effectstest.PushLibraryCard(me, game.Card{Name: "Bolt", TypeLine: "Instant"})
	life := me.Life
	hand := len(me.Hand.Cards)
	libraryBefore := len(me.Library.Cards)
	effectstest.CastCatalogSpell(t, g, "Stroke of Luck", "Sorcery", f090StrokeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.SlChoose(t, g, me.ID, bolt1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != hand+2 {
		t.Fatalf("hand %d, want %d: both Bolts", got, hand+2)
	}
	if me.Life != life-2 {
		t.Errorf("life %d, want %d: 1 for each card put into the hand", me.Life, life-2)
	}
	if got := len(me.Library.Cards); got != libraryBefore-2 {
		t.Errorf("library %d, want %d", got, libraryBefore-2)
	}
	bottom := map[string]bool{}
	for _, c := range me.Library.Cards[:2] {
		bottom[c.Name] = true
	}
	if !bottom["Bear"] || !bottom["Elk"] {
		t.Errorf("bottom two are %v, want Bear and Elk", bottom)
	}
	_, _, _ = bear, elk, bolt2
}

func TestOldF090UthgardtFuryKeepsOpponentsDamageThroughCleanup(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fury := effectstest.B12Push(g, me.ID, "Uthgardt Fury", "Enchantment", f090FuryOracle, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 9)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 9)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			switch g.Battlefield.Cards[i].InstanceID {
			case mine, theirs:
				g.Battlefield.Cards[i].DamageMarked = 3
			}
		}
	})
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if c, _ := effectstest.BattlefieldCard(g, theirs); c.DamageMarked != 3 {
		t.Errorf("an opponent's creature has %d damage after cleanup, want 3", c.DamageMarked)
	}
	if c, _ := effectstest.BattlefieldCard(g, mine); c.DamageMarked != 0 {
		t.Errorf("my own creature has %d damage after cleanup, want 0", c.DamageMarked)
	}
	// With the Fury gone the damage is removed as usual.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(fury); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if c, _ := effectstest.BattlefieldCard(g, theirs); c.DamageMarked != 0 {
		t.Errorf("without the Fury the opponent's creature still has %d damage", c.DamageMarked)
	}
}

func TestOldF090WaterWeirdGrowsOnANonlandTopCardAndOtherwiseMayMill(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	weird := effectstest.B12Push(g, me.ID, "Water Weird", "Creature — Elemental Weird", f090WeirdOracle, 3, 4)
	effectstest.PushLibraryCard(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, weird)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOneCounters(g, weird); n != 1 {
		t.Fatalf("%d counters after a nonland top card, want 1", n)
	}
}

func TestOldF090WaterWeirdOffersAMillWhenTheTopCardIsALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	weird := effectstest.B12Push(g, me.ID, "Water Weird", "Creature — Elemental Weird", f090WeirdOracle, 3, 4)
	effectstest.PushLibraryCard(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	library := len(me.Library.Cards)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, weird)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOneCounters(g, weird); n != 0 {
		t.Fatalf("%d counters after a land top card, want 0", n)
	}
	if len(g.PendingChoices) == 0 {
		t.Fatal("no mill question was asked")
	}
	effectstest.AnswerConfirmFor(t, g, me, true)
	if got := len(me.Library.Cards); got != library-1 {
		t.Errorf("library %d, want %d after the mill", got, library-1)
	}
}

func TestOldF090SubversiveAcolyteBecomesAHumanClericOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	acolyte := effectstest.B12Push(g, me.ID, "Subversive Acolyte", "Creature — Human", f090AcolyteOracle, 2, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "B", 6)
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, acolyte, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, acolyte); p != 3 || tough != 4 {
		t.Errorf("Acolyte is %d/%d, want 3/4", p, tough)
	}
	if !effectstest.HasKeywordOf(g, acolyte, "lifelink") {
		t.Error("no lifelink")
	}
	if err := g.ActivateCatalogAbility(me.ID, acolyte, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}}); err == nil {
		t.Error("activated a second time; the ability is once only")
	}
}

func TestOldF090SubversiveAcolytePhyrexianGetsTrampleAndTheSacrificeTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	acolyte := effectstest.B12Push(g, me.ID, "Subversive Acolyte", "Creature — Human", f090AcolyteOracle, 2, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "B", 6)
	if err := g.ActivateCatalogAbility(me.ID, acolyte, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, acolyte); p != 5 || tough != 5 {
		t.Errorf("Acolyte is %d/%d, want 5/5", p, tough)
	}
	if !effectstest.HasKeywordOf(g, acolyte, "trample") {
		t.Error("no trample")
	}
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(fodder, acolyte, 1); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) == 0 {
		t.Fatal("no sacrifice prompt after the Acolyte was dealt damage")
	}
	_ = fodder
}

func TestOldF090GemBazaarChoosesARandomColourAndAddsItThenRedraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bazaar := effectstest.B12Push(g, me.ID, "Gem Bazaar", "Land", f090BazaarOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	var first string
	g.WithWriteLock(func() { first = g.ChooseRandomColorForEffect(me.ID, bazaar) })
	if first == "" {
		t.Fatal("no colour chosen")
	}
	if got := f090ChosenColor(g, bazaar); got != first {
		t.Fatalf("stored colour %q, want %q", got, first)
	}
	effectstest.B23TapMana(t, g, me.ID, bazaar)
	if colors := effectstest.PoolColors(me); len(colors) != 1 || colors[0] != first {
		t.Errorf("pool %v, want one %s mana", colors, first)
	}
	if got := f090ChosenColor(g, bazaar); got == "" {
		t.Error("no colour chosen after the mana ability")
	}
}

func f090ChosenColor(g *game.Game, id uuid.UUID) string {
	var c string
	g.ReadSnapshot(func() { c = g.ChosenColorOf(id) })
	return c
}
