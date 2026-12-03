package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f142_cards_test.go — S82 GAP7 batch f142 (#6479): Vhal, Eager
// Scholar and its five specialized cards, and Sarevok, Deadly Usurper (S7-07).
// Sarevok the Usurper's family is built with its other cards, so its
// specialization is the engine's own event, emitted for the card.

const (
	f142VhalEager    = "a308d916-ec99-475c-ba44-0212812daf3f"
	f142VhalCreation = "189a8465-ad45-43fc-a65e-728930a48524"
	f142VhalElements = "817dda5d-acfd-47f6-ba57-b41b17db4821"
	f142VhalMortal   = "9e936885-0786-41b5-933a-d0953e751116"
	f142VhalProphecy = "f84bcd39-243d-4531-8320-48d6258d8833"
	f142VhalTactics  = "29732de3-d41d-493a-9bad-6d38e8b6ea3f"
	f142Sarevok      = "87457642-5036-48c6-9806-68a053cc8e57"
)

func TestF142EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f142VhalEager: "Vhal, Eager Scholar", f142VhalCreation: "Vhal, Scholar of Creation",
		f142VhalElements: "Vhal, Scholar of Elements", f142VhalMortal: "Vhal, Scholar of Mortality",
		f142VhalProphecy: "Vhal, Scholar of Prophecy", f142VhalTactics: "Vhal, Scholar of Tactics",
		f142Sarevok: "Sarevok, Deadly Usurper",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f142Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func f142Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f142Vhal(g *game.Game, me *game.Player, study int) uuid.UUID {
	id := effectstest.ApcB1Push(g, me.ID, "Vhal, Eager Scholar", "Legendary Creature — Human Wizard", f142VhalEager, "{2}{U}", 2, 2)
	if study > 0 {
		g.WithWriteLock(func() {
			if err := g.AddCounterForEffect(id, "study", study); err != nil {
				panic(err)
			}
		})
	}
	return id
}

// f142SpecializeNow specializes the card as the engine does, with the
// ability's resolution and any prompts left to the test.
func f142SpecializeNow(t *testing.T, g *game.Game, id uuid.UUID, color string) {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() { ok = g.SpecializeForEffect(id, color) })
	if !ok {
		t.Fatal("no specialize")
	}
	g.RunStateChecksForTest()
}

func f142LibraryCreature(name string, cost string) game.Card {
	return game.Card{Name: name, TypeLine: "Creature — Test", ManaCost: cost, Power: 1, Toughness: 1}
}

func f142OnBattlefield(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}

// {T}: draw a card, then discard a card, and a study counter on Vhal.
func TestF142EagerScholarLootsAndCollectsAStudyCounter(t *testing.T) {
	g, me, _ := f142Table(t)
	me.Hand.Cards = nil
	effectstest.GsSetLibrary(me, game.Card{Name: "Drawn", TypeLine: "Sorcery"}, game.Card{Name: "Next", TypeLine: "Sorcery"})
	id := f142Vhal(g, me, 0)
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("loot: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 {
		t.Fatalf("hand %d after the draw, want 1", me.Hand.Size())
	}
	effectstest.AnswerChooseCardsOrPick(t, g, me.ID, me.Hand.Cards[0].InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 0 || me.Graveyard.Size() != 1 {
		t.Errorf("hand %d graveyard %d, want the drawn card discarded", me.Hand.Size(), me.Graveyard.Size())
	}
	if c, _ := f142Card(g, id); c.Counters["study"] != 1 {
		t.Errorf("study counters %d, want 1", c.Counters["study"])
	}
}

// Specialize {5}: each color makes its form, and the study counters stay.
func TestF142EachColorMakesItsVhal(t *testing.T) {
	for color, name := range map[string]string{
		"G": "Vhal, Scholar of Creation", "W": "Vhal, Scholar of Tactics", "R": "Vhal, Scholar of Elements",
		"B": "Vhal, Scholar of Mortality", "U": "Vhal, Scholar of Prophecy",
	} {
		g, me, _ := f142Table(t)
		id := f142Vhal(g, me, 0)
		discard := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Discard", TypeLine: "Instant", ManaCost: "{1}",
				Colors: []string{color}, Owner: me.ID, Controller: me.ID})
		})
		for i := 0; i < 5; i++ {
			me.ManaPool.AddMana(game.ManaToken{Color: "C"})
		}
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
			t.Fatalf("%s: %v", color, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		c, ok := f142Card(g, id)
		if !ok || c.Name != name || c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
			t.Errorf("%s: %q %d/%d, want %s 4/4", color, c.Name, c.CurrentPower(), c.CurrentToughness(), name)
		}
	}
}

func TestF142ElementsDealsThatMuchDamageOnlyWhenCountersWereRemoved(t *testing.T) {
	g, me, opp := f142Table(t)
	troll := effectstest.B12Creature(g, opp.ID, "Troll", "Creature — Troll", 3, 3)
	id := f142Vhal(g, me, 3)
	f142SpecializeNow(t, g, id, "R")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, troll)
	effectstest.PassPriorityAroundTable(t, g)
	if f142OnBattlefield(g, troll) {
		t.Error("the Troll took 3 damage and lived")
	}
	if c, _ := f142Card(g, id); c.Counters["study"] != 0 {
		t.Errorf("%d study counters left", c.Counters["study"])
	}
	// No counters: no reflexive trigger, so no prompt.
	g2, me2, opp2 := f142Table(t)
	effectstest.B12Creature(g2, opp2.ID, "Troll", "Creature — Troll", 3, 3)
	id2 := f142Vhal(g2, me2, 0)
	f142SpecializeNow(t, g2, id2, "R")
	effectstest.PassPriorityAroundTable(t, g2)
	if effectstest.LatestPickTarget(g2, me2.ID) != nil {
		t.Error("a trigger asked for a target with no counters removed")
	}
}

func TestF142MortalityReturnsACreatureCardWithManaValueUpToTheCounters(t *testing.T) {
	g, me, opp := f142Table(t)
	small := effectstest.GraveyardCardOf(g, opp, "Small", "Creature — Bear", "{1}{G}", "")
	big := effectstest.GraveyardCardOf(g, me, "Big", "Creature — Bear", "{2}{G}", "")
	id := f142Vhal(g, me, 2)
	f142SpecializeNow(t, g, id, "B")
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: big}); err == nil {
		t.Fatal("a creature card with mana value 3 was accepted for two counters")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: small}); err != nil {
		t.Fatalf("the opponent's mana value 2 creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := f142Card(g, small)
	if !f142OnBattlefield(g, small) || !ok || c.Controller != me.ID {
		t.Errorf("Small: on battlefield %v, controller %v, want it under %v's control", f142OnBattlefield(g, small), c.Controller, me.ID)
	}
}

func TestF142TacticsDistributesThatManyCounters(t *testing.T) {
	g, me, opp := f142Table(t)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Bear", 2, 2)
	id := f142Vhal(g, me, 3)
	f142SpecializeNow(t, g, id, "W")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B17PickCardsDivided(t, g, me.ID, map[uuid.UUID]int{a: 2, b: 1}, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if ca, _ := f142Card(g, a); ca.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("A has %d counters, want 2", ca.Counters[game.CounterPlusOne])
	}
	if cb, _ := f142Card(g, b); cb.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("B has %d counters, want 1", cb.Counters[game.CounterPlusOne])
	}
}

func TestF142ProphecyLooksAtThatManyKeepsOneAndBottomsTheRest(t *testing.T) {
	g, me, _ := f142Table(t)
	me.Hand.Cards = nil
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "One", TypeLine: "Sorcery"}, game.Card{Name: "Two", TypeLine: "Sorcery"},
		game.Card{Name: "Three", TypeLine: "Sorcery"}, game.Card{Name: "Four", TypeLine: "Sorcery"},
		game.Card{Name: "Five", TypeLine: "Sorcery"})
	id := f142Vhal(g, me, 3)
	f142SpecializeNow(t, g, id, "U")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrPick(t, g, me.ID, ids[1])
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 || !me.Hand.Contains(ids[1]) {
		t.Fatalf("hand %v, want only Two", me.Hand.Cards)
	}
	if me.Library.Size() != 4 {
		t.Fatalf("library %d, want 4", me.Library.Size())
	}
	if top := me.Library.Cards[len(me.Library.Cards)-1]; top.InstanceID != ids[3] {
		t.Errorf("the top card is %q, want Four (the rest went to the bottom)", top.Name)
	}
}

func TestF142CreationSeeksTwoPutsOneOntoTheBattlefieldAndShufflesTheOther(t *testing.T) {
	g, me, _ := f142Table(t)
	me.Hand.Cards = nil
	ids := effectstest.GsSetLibrary(me,
		game.Card{Name: "Huge", TypeLine: "Creature — Test", ManaCost: "{5}", Power: 5, Toughness: 5},
		game.Card{Name: "Spell", TypeLine: "Sorcery", ManaCost: "{1}"},
		f142LibraryCreature("Cheap", "{1}"), f142LibraryCreature("Mid", "{1}{G}"))
	before := me.Library.Size()
	id := f142Vhal(g, me, 2)
	f142SpecializeNow(t, g, id, "G")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 2 {
		t.Fatalf("hand %d, want the two sought creature cards", me.Hand.Size())
	}
	effectstest.AnswerChooseCardsOrPick(t, g, me.ID, ids[3])
	effectstest.PassPriorityAroundTable(t, g)
	if !f142OnBattlefield(g, ids[3]) {
		t.Error("the chosen creature card did not enter the battlefield")
	}
	if me.Hand.Size() != 0 || me.Library.Size() != before-1 {
		t.Errorf("hand %d library %d, want the other card shuffled back (library %d)", me.Hand.Size(), me.Library.Size(), before-1)
	}
	if !me.Library.Contains(ids[2]) || me.Library.Contains(ids[0]) == false {
		t.Errorf("library contains Cheap %v Huge %v", me.Library.Contains(ids[2]), me.Library.Contains(ids[0]))
	}
}

func TestF142SarevokSeeksACreatureIntoTheGraveyardWithTwoDuplicates(t *testing.T) {
	g, me, _ := f142Table(t)
	effectstest.GsSetLibrary(me, game.Card{Name: "Spell", TypeLine: "Sorcery"},
		game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Power: 3, Toughness: 3})
	me.Graveyard.Cards = nil
	id := effectstest.ApcB1Push(g, me.ID, "Sarevok, Deadly Usurper", "Legendary Creature — Human Knight", f142Sarevok, "{3}{B}{B}", 4, 4)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventSpecialize, Actor: me.ID, CardID: id, OldZone: game.ZoneBattlefield})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	n, conjured := 0, 0
	for _, c := range me.Graveyard.Cards {
		if c.Name == "Ogre" {
			n++
			if c.Conjured {
				conjured++
			}
		}
	}
	if n != 3 || conjured != 2 {
		t.Errorf("graveyard has %d Ogres (%d conjured), want 3 (2 conjured)", n, conjured)
	}
}

func TestF142SarevokPumpsByTheCreatureCardsInYourGraveyard(t *testing.T) {
	g, me, _ := f142Table(t)
	id := effectstest.ApcB1Push(g, me.ID, "Sarevok, Deadly Usurper", "Legendary Creature — Human Knight", f142Sarevok, "{3}{B}{B}", 4, 4)
	effectstest.GraveyardCardOf(g, me, "A", "Creature — Bear", "{1}", "")
	effectstest.GraveyardCardOf(g, me, "B", "Creature — Bear", "{1}", "")
	effectstest.GraveyardCardOf(g, me, "C", "Sorcery", "{1}", "")
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PickCard(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := f142Card(g, id); c.CurrentPower() != 6 || c.CurrentToughness() != 4 {
		t.Errorf("Sarevok is %d/%d, want 6/4", c.CurrentPower(), c.CurrentToughness())
	}
}
