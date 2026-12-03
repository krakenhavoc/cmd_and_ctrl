package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f041 (#6479). Every test plays the real catalog entry through the engine.

const (
	f041Bayou   = "93dbcf2c-4126-48d1-8eab-f368efcf8e62"
	f041Death   = "f60d0b8c-3086-425f-a53a-769c5badab45"
	f041Turtle  = "01851796-44f3-47ee-b00b-f65e0ab97493"
	f041Elf     = "45f94525-84f6-462d-99da-14735f2c273c"
	f041Avenger = "c7e42151-ca0a-4079-a1bd-4ce9f764665c"
	f041Bird    = "3a8c92a9-22fe-4d03-b3fd-d9a699ad60a8"
	f041Angel   = "be58eb0f-97c9-4b16-af86-d76bf85996d8"
)

func TestF041CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f041Bayou: "Noxious Bayou", f041Death: "One with Death", f041Turtle: "Patient Turtle",
		f041Elf: "Plane-Merge Elf", f041Avenger: "Priority Avenger", f041Bird: "Recycla-bird",
		f041Angel: "Puresteel Angel",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF041NoxiousBayouAddsEitherColourAndAPoisonCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.B12Push(g, me.ID, "Noxious Bayou", "Land", f041Bayou, 0, 0)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("tap Noxious Bayou: %v", err)
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("pool = %+v, want one mana", me.ManaPool)
	}
	if got := me.Counters[game.CounterPoison]; got != 1 {
		t.Errorf("poison counters = %d, want 1", got)
	}
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{"B"}}); err == nil {
		t.Error("a tapped land tapped again")
	}
	if got := me.Counters[game.CounterPoison]; got != 1 {
		t.Errorf("poison counters after the refused tap = %d, want 1", got)
	}
}

func TestF041NoxiousBayouRefusesAColourItDoesNotMake(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.B12Push(g, me.ID, "Noxious Bayou", "Land", f041Bayou, 0, 0)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err == nil {
		t.Error("tapped for {R}")
	}
	if got := me.Counters[game.CounterPoison]; got != 0 {
		t.Errorf("poison counters after a refused tap = %d, want 0", got)
	}
}

func TestF041OneWithDeathEliminatesItsCaster(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "One with Death", "Instant", f041Death, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Eliminated {
		t.Error("the caster did not lose the game")
	}
	for _, s := range g.Seats[1:] {
		if s.Eliminated {
			t.Errorf("%s lost the game", s.Name)
		}
	}
}

func TestF041PatientTurtleEntersBigUnlessItsControllerWentFirst(t *testing.T) {
	for _, tc := range []struct {
		name  string
		first int
		want  int
	}{{"on the draw", 1, 2}, {"on the play", 0, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			g.StartingSeat = tc.first
			turtle := effectstest.CastCatalogSpell(t, g, "Patient Turtle", "Creature — Turtle", f041Turtle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.CounterCount(g, turtle, game.CounterPlusOne); got != tc.want {
				t.Errorf("entered with %d +1/+1 counters, want %d", got, tc.want)
			}
		})
	}
}

func TestF041PriorityAvengerBarsInstantsOnAnEmptyStackOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Priority Avenger", "Creature — Bird Wizard", f041Avenger, 3, 4)
	effectstest.AdvanceToMain(t, g)
	instant := game.Card{Name: "Lightning Test", TypeLine: "Instant", Owner: me.ID, Controller: me.ID}
	if err := effectstest.CastGateFor(g, me.ID, instant, game.ZoneHand); err == nil {
		t.Error("an instant could be cast with an empty stack")
	}
	sorcery := game.Card{Name: "Sorcery Test", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID}
	if err := effectstest.CastGateFor(g, me.ID, sorcery, game.ZoneHand); err != nil {
		t.Errorf("a sorcery was barred: %v", err)
	}
	// With a spell on the stack the instant is castable, by any player.
	effectstest.CastCatalogSpell(t, g, "Patient Turtle", "Creature — Turtle", f041Turtle, nil)
	opp := g.Seats[1]
	oppInstant := game.Card{Name: "Lightning Test", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID}
	if err := effectstest.CastGateFor(g, opp.ID, oppInstant, game.ZoneHand); err != nil {
		t.Errorf("an instant was barred with a spell on the stack: %v", err)
	}
}

func TestF041RecyclaBirdPassesItsFlyingToACreatureWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bird := effectstest.B12Push(g, me.ID, "Recycla-bird", "Creature — Bird", f041Bird, 1, 1)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, bird)
	g.RunStateChecksForTest()
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, bear, game.CounterFlying); got != 1 {
		t.Errorf("the Bear has %d flying counters, want 1", got)
	}
}

// f041Landship runs my upkeep with `top` seeded on my library and returns the reveal prompt, nil
// when the landship look offered none.
func f041Landship(t *testing.T, g *game.Game, me *game.Player, top, topType string) *game.PendingChoice {
	t.Helper()
	effectstest.SeedLibraryTop(me, top, topType, "")
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	return effectstest.LatestChooseCardsFor(g, me.ID)
}

func TestF041PlaneMergeElfMakesAnElfWhenALandIsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Plane-Merge Elf", "Creature — Elf Warrior", f041Elf, 3, 3)
	p := f041Landship(t, g, me, "Forest", "Basic Land — Forest")
	if p == nil || len(p.ChooseCards) != 1 {
		t.Fatalf("no reveal offer: %+v", p)
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{p.ChooseCards[0]}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldByName(g, "Elf Warrior") == uuid.Nil {
		t.Error("no Elf Warrior token after revealing a land")
	}
}

func TestF041PlaneMergeElfOffersNothingForANonlandAndCanBeDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Plane-Merge Elf", "Creature — Elf Warrior", f041Elf, 3, 3)
	if p := f041Landship(t, g, me, "Bear", "Creature — Bear"); p != nil {
		t.Errorf("offered a reveal for a nonland: %+v", p)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.B12Push(g2, me2.ID, "Plane-Merge Elf", "Creature — Elf Warrior", f041Elf, 3, 3)
	p := f041Landship(t, g2, me2, "Forest", "Basic Land — Forest")
	if p == nil {
		t.Fatal("no offer for a land")
	}
	if err := g2.ResolveChooseCards(p.ID, me2.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if effectstest.FindBattlefieldByName(g2, "Elf Warrior") != uuid.Nil {
		t.Error("an Elf Warrior token appeared though the land was not revealed")
	}
}

func TestF041PlaneMergeElfKinfallPumpsOnlyForASharedType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elf := effectstest.B12Push(g, me.ID, "Plane-Merge Elf", "Creature — Elf Warrior", f041Elf, 3, 3)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceToMain(t, g)
	// A Warrior (shares Warrior) enters: everyone gets +1/+1.
	effectstest.EnterFromHand(t, g, me.ID, "Mercenary", "Creature — Human Warrior", "")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, elf); p != 4 {
		t.Errorf("Plane-Merge Elf power %d after a shared-type creature entered, want 4", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 3 {
		t.Errorf("Bear power %d, want 3", p)
	}
	// A creature sharing no type does nothing more.
	effectstest.EnterFromHand(t, g, me.ID, "Cat", "Creature — Cat", "")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, elf); p != 4 {
		t.Errorf("Plane-Merge Elf power %d after an unrelated creature entered, want 4", p)
	}
	// An opponent's creature never triggers it, even with a shared type.
	effectstest.EnterFromHand(t, g, g.Seats[1].ID, "Elf Scout", "Creature — Elf Scout", "")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, elf); p != 4 {
		t.Errorf("Plane-Merge Elf power %d after an opponent's creature entered, want 4", p)
	}
}

func TestF041PuresteelAngelExilesOnlyColoredArtifactsWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	colored := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blue Gizmo",
		TypeLine: "Artifact", Colors: []string{"U"}, Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
	plain := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Plain Gizmo",
		TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	angel := effectstest.CastCatalogSpell(t, g, "Puresteel Angel", "Artifact Creature — Angel", f041Angel, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, colored) {
		t.Error("the colored artifact is still on the battlefield")
	}
	for name, id := range map[string]uuid.UUID{"colorless artifact": plain, "creature": bear, "Angel": angel} {
		if !effectstest.BattlefieldHas(g, id) {
			t.Errorf("the %s was exiled", name)
		}
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, angel, "indestructible") || !effectstest.HasKeywordOnBattlefield(t, g, angel, "flying") {
		t.Error("the Angel lacks flying or indestructible")
	}
}

func TestF041PuresteelAngelEmblemTurnsALossIntoAReset(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	angel := effectstest.PushCatalogPermanent(g, me.ID, "Puresteel Angel", "Artifact Creature — Angel", f041Angel, false)
	effectstest.DealCombatDamageToPlayer(g, angel, g.Seats[1].ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatalf("emblems after the combat damage: %+v", me.Emblems)
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Bones", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	libBefore := len(me.Library.Cards)
	me.Life = 0
	me.Counters = map[string]int{game.CounterPoison: 6}
	me.Poison = 6
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Fatal("the player lost the game despite the emblem")
	}
	if me.Life != 20 {
		t.Errorf("life = %d, want 20", me.Life)
	}
	if got := me.Counters[game.CounterPoison]; got != 0 {
		t.Errorf("poison counters = %d, want 0", got)
	}
	if len(me.Graveyard.Cards) != 0 || len(me.Library.Cards) != libBefore+1 {
		t.Errorf("graveyard %d, library %d (was %d): the graveyard did not shuffle into the library",
			len(me.Graveyard.Cards), len(me.Library.Cards), libBefore)
	}
	if len(me.Emblems.Cards) != 0 {
		t.Errorf("the emblem was not lost: %d left", len(me.Emblems.Cards))
	}
	// The emblem is a single use: the next loss is not replaced.
	me.Life = 0
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("a second loss was replaced")
	}
}

func TestF041PuresteelAngelEmblemDoesNotStopAConcession(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	angel := effectstest.PushCatalogPermanent(g, me.ID, "Puresteel Angel", "Artifact Creature — Angel", f041Angel, false)
	effectstest.DealCombatDamageToPlayer(g, angel, g.Seats[1].ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.Concede(me.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if !me.Eliminated {
		t.Error("the emblem stopped a concession (CR 104.3a)")
	}
}
