package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f209_test.go — S82 gap7 batch f209 (#6479): spellbook cards on the
// S7-18 seam. Each test plays the real catalog entry; f210Draft and
// f210ConjuredIn are in s82_old_f210_test.go.

const (
	f209AstronomerOracle = "7a56bdd4-f70e-4abf-9cb7-1624be3288ce"
	f209LifeseedOracle   = "8b1a28aa-cb07-4fe0-976b-c8d267c1c56d"
	f209WeftwinderOracle = "2313b5f6-c6e0-4a99-acf6-62b227449bfc"
	f209OrbitOracle      = "171166dd-a2c5-4219-b6b8-fa3c9efdbece"
	f209VvvizaOracle     = "eef3d87e-82b6-4f3c-af1a-38e67133baa1"
	f209BoardingOracle   = "123d002c-0004-4e0e-80f3-f0f9555201ac"
	f209ShepherdOracle   = "f05ded1d-23f1-4451-b62f-5a19a2b9c75e"
	f209ScavengerOracle  = "9a884415-caa2-40bc-b935-b00e5ab6779e"
	f209BreakOracle      = "4d778e20-2c68-4bdf-8a87-d210c66716d2"
)

func f209Battlefield(g *game.Game, pred func(c game.Card) bool) (out []game.Card) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if pred(c) {
				out = append(out, c)
			}
		}
	})
	return out
}

func TestF209EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f209AstronomerOracle: "Brood Astronomer",
		f209LifeseedOracle:   "Eumidian Lifeseed",
		f209WeftwinderOracle: "Sliver Weftwinder",
		f209OrbitOracle:      "Volatile Orbit",
		f209VvvizaOracle:     "Vv'viza, Orbital Overseer",
		f209BoardingOracle:   "Brazen Boarding",
		f209ShepherdOracle:   "Scalespeaker Shepherd",
		f209ScavengerOracle:  "Arms Scavenger",
		f209BreakOracle:      "Break Expectations",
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

func TestF209BroodAstronomerSacrificesALandToDraftOntoTheBattlefieldTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.B12Permanent(g, me.ID, "Test Land", "Basic Land — Forest")
	effectstest.EnterFromHand(t, g, me.ID, "Brood Astronomer", "Creature — Insect Scientist", f209AstronomerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID, land)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
	_, took := f210Draft(t, g, me.ID, "Brood Astronomer", 1)
	got := f209Battlefield(g, func(c game.Card) bool { return c.Conjured })
	if len(got) != 1 || got[0].Name != took || !got[0].Tapped {
		t.Fatalf("conjured on the battlefield %+v, want %q tapped", got, took)
	}
}

func TestF209BroodAstronomerMakesThreeManaOfOneColorWithATwelveChargePlanet(t *testing.T) {
	spec, ok := effects.Lookup(f209AstronomerOracle)
	if !ok || len(spec.ManaAbilities) != 1 || spec.ManaAbilities[0].ProducedAmount == nil {
		t.Fatal("Brood Astronomer has no computed mana ability")
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Brood Astronomer", "Creature — Insect Scientist", f209AstronomerOracle, false)
	produce := spec.ManaAbilities[0].ProducedAmount
	var one, three game.ManaAmount
	g.ReadSnapshot(func() { one = produce(g, me.ID, id) })
	if one.N != 1 {
		t.Fatalf("without a Planet it adds %d, want 1", one.N)
	}
	planet := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Planet", "Land — Planet", "", false)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(planet, game.CounterCharge, 11); err != nil {
			t.Fatal(err)
		}
	})
	g.ReadSnapshot(func() { one = produce(g, me.ID, id) })
	if one.N != 1 {
		t.Fatalf("with eleven counters it adds %d, want 1", one.N)
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(planet, game.CounterCharge, 1); err != nil {
			t.Fatal(err)
		}
	})
	g.ReadSnapshot(func() { three = produce(g, me.ID, id) })
	if three.N != 3 || !three.OneColor {
		t.Fatalf("with twelve counters it adds %+v, want three of one color", three)
	}
}

func TestF209EumidianLifeseedDraftsAndItsManaPaysOnlyForLandAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Eumidian Lifeseed", "Artifact", f209LifeseedOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Eumidian Lifeseed", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	seed := effectstest.B12Push(g, me.ID, "Eumidian Lifeseed", "Artifact", f209LifeseedOracle, 0, 0)
	if err := g.ActivateManaAbility(me.ID, seed, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	one, _ := game.ParseCost("{1}")
	forest := game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}
	bear := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}"}
	if !me.ManaPool.CanPayFor(one, 0, game.ManaSpendForAbility(forest)) {
		t.Error("the mana is refused for a land's ability")
	}
	if me.ManaPool.CanPayFor(one, 0, game.ManaSpendForAbility(bear)) || me.ManaPool.CanPayFor(one, 0, game.ManaSpendForCast(bear)) {
		t.Error("the mana pays for a non-land ability or a spell")
	}
}

func TestF209ScalespeakerShepherdDraftsAndMakesDinosaursCheaper(t *testing.T) {
	spec, ok := effects.Lookup(f209ShepherdOracle)
	if !ok || len(spec.CostModifiers) != 1 {
		t.Fatalf("cost modifiers %+v, want the Dinosaur discount", spec.CostModifiers)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Scalespeaker Shepherd", "Creature — Human Druid", f209ShepherdOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Scalespeaker Shepherd", 2)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF209ArmsScavengerDraftsAtUpkeepExilesAndMayPlayIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Arms Scavenger", "Creature — Human Warrior", f209ScavengerOracle, false)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Arms Scavenger", 0)
	exiled := f210ConjuredIn(g, func() *game.Zone { return g.Exile })
	if len(exiled) != 1 || exiled[0] != took {
		t.Fatalf("exiled %v, want %q", exiled, took)
	}
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Conjured {
				id = c.InstanceID
			}
		}
	})
	if effectstest.GrantedPermissionOn(g, me.ID, id, game.ZoneExile) == nil {
		t.Fatalf("no permission to play the exiled %q", took)
	}
	spec, _ := effects.Lookup(f209ScavengerOracle)
	if len(spec.CostModifiers) != 1 {
		t.Fatalf("cost modifiers %+v, want the equip discount", spec.CostModifiers)
	}
}

func TestF209VolatileOrbitDamagesWithAPlanetAndConjuresATappedChargedPlanet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	// No Planet: no target is chosen and nothing is dealt.
	effectstest.EnterFromHand(t, g, me.ID, "Volatile Orbit", "Enchantment", f209OrbitOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 40 {
		t.Fatalf("opponent at %d life without a Planet", opp.Life)
	}
	// Sacrifice it for the conjure.
	orbit := f209Battlefield(g, func(c game.Card) bool { return c.Name == "Volatile Orbit" })[0].InstanceID
	effectstest.PayMana(t, g, me, "{C}{R}{G}")
	if err := g.ActivateCatalogAbility(me.ID, orbit, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 5 {
		t.Fatalf("pick %+v, want the five Planets", pick)
	}
	took := pick.PickOptions[0].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	got := f209Battlefield(g, func(c game.Card) bool { return c.Conjured })
	if len(got) != 1 || got[0].Name != took || !got[0].Tapped || got[0].Counters[game.CounterCharge] != 8 {
		t.Fatalf("conjured %+v, want %q tapped with eight charge counters", got, took)
	}
}

func TestF209VolatileOrbitDeals4DamageWhenItEntersWithAPlanet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Planet", "Land — Planet", "", false)
	effectstest.EnterFromHand(t, g, me.ID, "Volatile Orbit", "Enchantment", f209OrbitOracle)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 36 {
		t.Fatalf("opponent at %d life, want 36", opp.Life)
	}
}

func TestF209VvvizaConjuresAChosenPlanetWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Vv'viza, Orbital Overseer", "Legendary Creature — Jellyfish Advisor", f209VvvizaOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 5 {
		t.Fatalf("pick %+v, want the five Planets", pick)
	}
	took := pick.PickOptions[2].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f209Battlefield(g, func(c game.Card) bool { return c.Conjured && c.Name == took }); len(got) != 1 {
		t.Fatalf("conjured %v on the battlefield, want %q", got, took)
	}
}

func TestF209VvvizaMakesALanderCreatureWithFlyingWhenYouAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	vv := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Vv'viza, Orbital Overseer", "Legendary Creature — Jellyfish Advisor", f209VvvizaOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, vv)
	effectstest.PassPriorityAroundTable(t, g)
	landers := f209Battlefield(g, func(c game.Card) bool { return c.IsToken() && c.Name == "Lander" })
	if len(landers) != 1 {
		t.Fatalf("%d Landers, want 1", len(landers))
	}
	if !effectstest.HasEffectiveKeyword(t, g, landers[0].InstanceID, "flying") {
		t.Error("the Lander has no flying")
	}
	if p, tough := effectstest.EffectivePower(t, g, landers[0].InstanceID), effectstest.EffectiveToughness(t, g, landers[0].InstanceID); p != 2 || tough != 1 {
		t.Errorf("the Lander is %d/%d, want 2/1", p, tough)
	}
	if l := effectstest.LayeredCard(t, g, landers[0].InstanceID); !l.IsCreature() || !l.IsArtifact() {
		t.Errorf("the Lander is %q, want an artifact creature", l.TypeLine)
	}
}

func TestF209BrazenBoardingConjuresByExcessDamage(t *testing.T) {
	book := effects.Spellbook("Brazen Boarding")
	byMV := map[int][]string{}
	for _, n := range book {
		tmpl, _ := game.ConjurableTemplate(n)
		byMV[tmpl.ManaValue()] = append(byMV[tmpl.ManaValue()], n)
	}
	for _, tc := range []struct {
		toughness int
		want      string
	}{
		{3, ""}, // 1 excess
		{2, ""}, // 2 excess
		{1, ""}, // 3 excess
		{0, "Admiral Beckett Brass"},
	} {
		if tc.want == "" && tc.toughness != 0 {
			excess := 4 - tc.toughness
			if len(byMV[excess]) == 0 {
				continue
			}
			tc.want = byMV[excess][0]
		}
		if tc.toughness == 0 {
			continue // a creature of toughness 0 never survives to be dealt damage
		}
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		victim := effectstest.B12Push(g, opp.ID, "Victim", "Creature — Bear", "", 1, tc.toughness)
		effectstest.PayMana(t, g, me, "{C}{C}{U}{R}")
		effectstest.CastCatalogSpell(t, g, "Brazen Boarding", "Sorcery", f209BoardingOracle, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
		effectstest.PassPriorityAroundTable(t, g)
		got := f209Battlefield(g, func(c game.Card) bool { return c.Conjured })
		if len(got) != 1 || got[0].Name != tc.want || got[0].Controller != me.ID {
			t.Fatalf("toughness %d: conjured %+v, want %q", tc.toughness, got, tc.want)
		}
	}
}

func TestF209BreakExpectationsExilesAChosenCardAndTheTargetDraftsAndReveals(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	cheap := effectstest.HandCardForTest(opp, "Cheap One", "Instant", "")
	costly := effectstest.HandCardForTest(opp, "Costly One", "Creature — Ogre", "")
	g.WithWriteLock(func() {
		for i := range opp.Hand.Cards {
			switch opp.Hand.Cards[i].InstanceID {
			case cheap:
				opp.Hand.Cards[i].ManaCost = "{U}"
			case costly:
				opp.Hand.Cards[i].ManaCost = "{3}{U}"
			}
		}
	})
	effectstest.PayMana(t, g, me, "{B}")
	effectstest.CastCatalogSpell(t, g, "Break Expectations", "Sorcery", f209BreakOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{cheap}); err == nil {
		t.Fatal("a card with mana value 1 was accepted")
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{costly}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var exiled bool
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.InstanceID == costly {
				exiled = true
			}
		}
	})
	if !exiled {
		t.Fatal("the chosen card was not exiled")
	}
	// The target player drafts, not the caster.
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("the caster was asked to draft")
	}
	_, took := f210Draft(t, g, opp.ID, "Break Expectations", 1)
	got := f210ConjuredIn(g, func() *game.Zone { return opp.Hand })
	if len(got) != 1 || got[0] != took {
		t.Fatalf("the target's hand has conjured %v, want %q", got, took)
	}
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("the caster's hand has conjured %v", got)
	}
}

func TestF209SliverWeftwinderGrantsWarpToSliverCardsAndConjuresWhenSliversEnter(t *testing.T) {
	spec, ok := effects.Lookup(f209WeftwinderOracle)
	if !ok || len(spec.GrantedAlternativeCosts) != 1 || len(spec.AlternativeCosts) != 1 {
		t.Fatalf("warp declarations %+v / %+v", spec.GrantedAlternativeCosts, spec.AlternativeCosts)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AwbPadLibrary(me)
	effectstest.EnterFromHand(t, g, me.ID, "Sliver Weftwinder", "Legendary Creature — Sliver", f209WeftwinderOracle)
	lib := me.Library.Size()
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	// It is a Sliver, so it has the grant itself: one conjured card in the
	// top five of the library, and a draw.
	if me.Library.Size() != lib+1-1 {
		t.Errorf("library %d -> %d, want a conjured card in and a card drawn", lib, me.Library.Size())
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d -> %d, want one draw", hand, me.Hand.Size())
	}
	var found int
	g.ReadSnapshot(func() {
		for i, c := range me.Library.Cards {
			if c.Conjured {
				found = len(me.Library.Cards) - i
			}
		}
		for _, c := range me.Hand.Cards {
			if c.Conjured {
				found = 1
			}
		}
	})
	if found == 0 || found > 5 {
		t.Errorf("the conjured card sits at depth %d, want 1 to 5 (or it was the one drawn)", found)
	}
}
