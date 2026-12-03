package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f143_cards_test.go — S82 GAP7 batch f143 (#6479): Wyll,
// Pact-Bound Duelist and its five specialized cards, and Wilson, Bear
// Comrade (S7-07).

const (
	f143WilsonComrade = "1e283fbe-d235-45f9-a69f-1dfab6a5cc57"
	f143WyllDuelist   = "b2d74afb-90bf-49fd-8280-7fddf8700174"
	f143WyllBlade     = "c1cdb8fa-adae-47c1-a81d-d296590d8280"
	f143WyllCelestial = "a74d6cb3-e2e0-4deb-8fce-971a341c1999"
	f143WyllElder     = "bf15a083-99ba-40e7-8cab-722ef1e39fb6"
	f143WyllFey       = "bd276f47-63a1-49e8-9f6e-ed88ef3b9c45"
	f143WyllFiend     = "a65cb73e-d654-4975-8e6d-2842a0bae38d"
)

func TestF143EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f143WilsonComrade: "Wilson, Bear Comrade", f143WyllDuelist: "Wyll, Pact-Bound Duelist",
		f143WyllBlade: "Wyll of the Blade Pact", f143WyllCelestial: "Wyll of the Celestial Pact",
		f143WyllElder: "Wyll of the Elder Pact", f143WyllFey: "Wyll of the Fey Pact", f143WyllFiend: "Wyll of the Fiend Pact",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f143Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func f143Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f143OnBattlefield(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}

func f143Wyll(g *game.Game, me *game.Player, name, oracle, cost string) uuid.UUID {
	return effectstest.ApcB1Push(g, me.ID, name, "Legendary Creature — Human Warlock", oracle, cost, 5, 5)
}

// f143Specializes is the card specializing: the engine's own event, emitted
// for a card that is already the specialized one.
func f143Specializes(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventSpecialize, Actor: me.ID, CardID: id, OldZone: game.ZoneBattlefield})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

// Specialize on the two parents: the colour of the discarded card picks the form.
func TestF143SpecializeMakesEachForm(t *testing.T) {
	type form struct {
		name string
		p, t int
	}
	for _, tc := range []struct {
		parent, name, typeLine, cost string
		mana                         int
		forms                        map[string]form
	}{
		{f143WilsonComrade, "Wilson, Bear Comrade", "Legendary Creature — Bear Warrior", "{1}{G}", 4, map[string]form{
			"U": {"Wilson, Subtle Bear", 3, 3}, "G": {"Wilson, Majestic Bear", 4, 4}, "B": {"Wilson, Fearsome Bear", 3, 3},
			"R": {"Wilson, Ardent Bear", 3, 3}, "W": {"Wilson, Urbane Bear", 3, 3}}},
		{f143WyllDuelist, "Wyll, Pact-Bound Duelist", "Legendary Creature — Human Warlock", "{3}{R}{R}", 2, map[string]form{
			"R": {"Wyll of the Blade Pact", 5, 5}, "W": {"Wyll of the Celestial Pact", 5, 5}, "U": {"Wyll of the Elder Pact", 5, 5},
			"G": {"Wyll of the Fey Pact", 5, 5}, "B": {"Wyll of the Fiend Pact", 5, 5}}},
	} {
		for color, want := range tc.forms {
			g, me, _ := f143Table(t)
			id := effectstest.ApcB1Push(g, me.ID, tc.name, tc.typeLine, tc.parent, tc.cost, 2, 2)
			discard := uuid.New()
			g.WithWriteLock(func() {
				me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Discard", TypeLine: "Instant", ManaCost: "{1}",
					Colors: []string{color}, Owner: me.ID, Controller: me.ID})
			})
			for i := 0; i < tc.mana; i++ {
				me.ManaPool.AddMana(game.ManaToken{Color: "C"})
			}
			if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
				t.Fatalf("%s %s: %v", tc.name, color, err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			// A Wyll asks whether to sacrifice; decline by answering with no card.
			c, ok := f143Card(g, id)
			if !ok || c.Name != want.name {
				t.Errorf("%s %s: became %q, want %s", tc.name, color, c.Name, want.name)
			}
		}
	}
}

func TestF143DuelistStealsAnArtifactOrCreatureWithManaValueFourOrLess(t *testing.T) {
	g, me, opp := f143Table(t)
	small := effectstest.ApcB1Push(g, opp.ID, "Small", "Creature — Bear", "", "{3}", 2, 2)
	big := effectstest.ApcB1Push(g, opp.ID, "Big", "Creature — Giant", "", "{4}{G}", 5, 5)
	rock := effectstest.PushGraveyardPermanent(opp, "Rock", "Artifact", "{2}")
	_ = rock
	for i := 0; i < 5; i++ {
		me.ManaPool.AddMana(game.ManaToken{Color: "R"})
	}
	effectstest.CastFromHandForTest(t, g, me, "Wyll, Pact-Bound Duelist", "Legendary Creature — Human Warlock", "{3}{R}{R}", f143WyllDuelist, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: big}); err == nil {
		t.Fatal("a creature with mana value 5 was accepted")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: small}); err != nil {
		t.Fatalf("the mana value 3 creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := f143Card(g, small); c.Controller != me.ID {
		t.Errorf("the creature is controlled by %v, want %v", c.Controller, me.ID)
	}
}

func f143SacrificeAnswer(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	effectstest.AnswerChooseCardsOrPick(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF143BladeUntapsAndAddsACombatAndMainPhase(t *testing.T) {
	g, me, _ := f143Table(t)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	id := f143Wyll(g, me, "Wyll of the Blade Pact", f143WyllBlade, "{3}{R}{R}{R}")
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(id) })
	f143Specializes(t, g, me, id)
	f143SacrificeAnswer(t, g, me, fodder)
	if f143OnBattlefield(g, fodder) {
		t.Error("the sacrificed creature is still on the battlefield")
	}
	if c, _ := f143Card(g, id); c.Tapped {
		t.Error("Wyll did not untap")
	}
	first := effectstest.StepOnce(t, g)
	if first.Step != game.StepBeginCombat {
		t.Fatalf("after the main phase: %s, want an additional combat", first.Step)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	second := effectstest.StepOnce(t, g)
	if second.Step != game.StepPrecombatMain && second.Step != game.StepPostcombatMain {
		t.Errorf("after the additional combat: %s, want an additional main phase", second.Step)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if third := effectstest.StepOnce(t, g); third.Step != game.StepBeginCombat {
		t.Errorf("after the additional main phase: %s, want the turn's own combat", third.Step)
	}
}

func TestF143BladeDoesNothingIfNothingWasSacrificed(t *testing.T) {
	g, me, _ := f143Table(t)
	id := f143Wyll(g, me, "Wyll of the Blade Pact", f143WyllBlade, "{3}{R}{R}{R}")
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(id) })
	f143Specializes(t, g, me, id)
	// Nothing else to sacrifice: no question, no untap, no phases.
	if c, _ := f143Card(g, id); !c.Tapped {
		t.Error("Wyll untapped without a sacrifice")
	}
	if first := effectstest.StepOnce(t, g); first.Step != game.StepBeginCombat {
		t.Fatalf("after the main phase: %s, want the turn's own combat", first.Step)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if second := effectstest.StepOnce(t, g); second.Step != game.StepPostcombatMain {
		t.Errorf("after the turn's own combat: %s, want the postcombat main phase (no additional phases)", second.Step)
	}
}

func TestF143CelestialReturnsACreatureWithHasteAndSacrificesBigOnes(t *testing.T) {
	for _, tc := range []struct {
		mv   string
		dies bool
	}{{"{3}", false}, {"{3}{G}", true}} {
		g, me, _ := f143Table(t)
		fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
		back := effectstest.GraveyardCardOf(g, me, "Back", "Creature — Bear", tc.mv, "")
		id := f143Wyll(g, me, "Wyll of the Celestial Pact", f143WyllCelestial, "{3}{R}{R}{W}")
		f143Specializes(t, g, me, id)
		f143SacrificeAnswer(t, g, me, fodder)
		effectstest.PickCard(t, g, me.ID, back)
		effectstest.PassPriorityAroundTable(t, g)
		c, ok := f143Card(g, back)
		if !ok || !f143OnBattlefield(g, back) || !game.HasKeyword(&c, "haste") {
			t.Fatalf("%s: on battlefield %v, haste %v; want it back with haste", tc.mv, f143OnBattlefield(g, back), game.HasKeyword(&c, "haste"))
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		if got := !f143OnBattlefield(g, back); got != tc.dies {
			t.Errorf("%s: sacrificed at the end step = %v, want %v", tc.mv, got, tc.dies)
		}
	}
}

func TestF143ElderReturnsAnInstantOrSorceryToHand(t *testing.T) {
	g, me, _ := f143Table(t)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	bolt := effectstest.GraveyardCardOf(g, me, "Bolt", "Instant", "{R}", "")
	bear := effectstest.GraveyardCardOf(g, me, "Bear", "Creature — Bear", "{1}", "")
	id := f143Wyll(g, me, "Wyll of the Elder Pact", f143WyllElder, "{3}{U}{R}{R}")
	f143Specializes(t, g, me, id)
	f143SacrificeAnswer(t, g, me, fodder)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err == nil {
		t.Fatal("a creature card was accepted")
	}
	effectstest.PickCard(t, g, me.ID, bolt)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bolt) {
		t.Error("the instant did not return to hand")
	}
}

func TestF143FeyGetsPlusThreeAndTramplePerpetually(t *testing.T) {
	g, me, _ := f143Table(t)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	id := f143Wyll(g, me, "Wyll of the Fey Pact", f143WyllFey, "{3}{R}{R}{G}")
	f143Specializes(t, g, me, id)
	f143SacrificeAnswer(t, g, me, fodder)
	c, _ := f143Card(g, id)
	if c.CurrentPower() != 8 || c.CurrentToughness() != 8 || !game.HasKeyword(&c, "trample") {
		t.Errorf("Wyll is %d/%d trample %v, want 8/8 with trample", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "trample"))
	}
}

func TestF143FiendDrawsThreeUnlessTheOpponentPaysFiveLife(t *testing.T) {
	for _, pay := range []bool{false, true} {
		g, me, opp := f143Table(t)
		fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
		id := f143Wyll(g, me, "Wyll of the Fiend Pact", f143WyllFiend, "{3}{B}{R}{R}")
		effectstest.GsSetLibrary(me, game.Card{Name: "A", TypeLine: "Sorcery"}, game.Card{Name: "B", TypeLine: "Sorcery"},
			game.Card{Name: "C", TypeLine: "Sorcery"}, game.Card{Name: "D", TypeLine: "Sorcery"})
		before, life := me.Hand.Size(), opp.Life
		f143Specializes(t, g, me, id)
		f143SacrificeAnswer(t, g, me, fodder)
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			effectstest.PickPlayer(t, g, me.ID, opp.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, opp.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		drew := me.Hand.Size() - before
		if pay && (drew != 0 || opp.Life != life-5) {
			t.Errorf("paid: drew %d, opponent at %d, want 0 and %d", drew, opp.Life, life-5)
		}
		if !pay && (drew != 3 || opp.Life != life) {
			t.Errorf("declined: drew %d, opponent at %d, want 3 and %d", drew, opp.Life, life)
		}
	}
}
