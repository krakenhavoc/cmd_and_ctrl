package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d114_cards_test.go — Champions of Kamigawa, S82 OLD gap batch d114
// (#5603), played through the real catalog entries.

const (
	d114Fire     = "c7b088d6-031b-4e50-aa07-69f4fd26df79"
	d114Rage     = "aba1d01e-c340-47a3-8432-9d8c4a5cdfe0"
	d114Web      = "8e3eafd7-5823-4cc1-bdb8-c456580e395a"
	d114Winds    = "87f746a3-ca6b-404e-99cc-290a0b23f9c4"
	d114Restrain = "efb91243-2617-495f-adb0-1c26a669fb80"
	d114Nagao    = "6207ec81-342a-49e4-ae07-426397eef0ec"
	d114Cutthr   = "a323a3af-8a74-433c-8994-707a09ef3a0c"
	d114Ronin    = "0f9672ac-f4fc-46e8-9fe5-93b3e66810a4"
	d114Dealings = "9d52641e-b9ad-4781-a374-1d2868eb32a8"
	d114Night    = "916bd025-c44f-49c9-8d76-4b7b2f9a8ba3"
)

func TestD114EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d114Fire: "Myojin of Cleansing Fire", d114Rage: "Myojin of Infinite Rage", d114Web: "Myojin of Life's Web",
		d114Winds: "Myojin of Seeing Winds", d114Restrain: "Mystic Restraints", d114Nagao: "Nagao, Bound by Honor",
		d114Cutthr: "Nezumi Cutthroat", d114Ronin: "Nezumi Ronin", d114Dealings: "Night Dealings",
		d114Night: "Night of Souls' Betrayal",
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

// d114CastMyojin casts a Myojin from hand and checks the divinity counter and
// the indestructible it gives.
func d114CastMyojin(t *testing.T, g *game.Game, name, oracle, cost, color string, p, tough int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, color+color+color+color+color+color+color+color+color+color)
	id := effectstest.CastFromHand(t, g, game.Card{Name: name, TypeLine: "Legendary Creature — Spirit", ManaCost: cost,
		OracleID: oracle, Power: p, Toughness: tough, Colors: []string{color}}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, "divinity"); got != 1 {
		t.Fatalf("%s: %d divinity counters after a hand cast, want 1", name, got)
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, id, "indestructible") {
		t.Fatalf("%s: no indestructible with the counter", name)
	}
	return id
}

func d114Activate(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := effectstest.CounterCount(g, id, "divinity"); got != 0 {
		t.Errorf("the counter is the cost: %d left", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.EffectiveAbilitiesContain(t, g, id, "indestructible") {
		t.Error("still indestructible with no counter")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a second activation with no counter was accepted")
	}
}

func TestD114MyojinsEnterWithNoCounterUnlessCastFromHand(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Myojin of Cleansing Fire", d114Fire}, {"Myojin of Infinite Rage", d114Rage},
		{"Myojin of Life's Web", d114Web}, {"Myojin of Seeing Winds", d114Winds},
	} {
		g := effectstest.NewCatalogGame(t)
		id := effectstest.HobEnter(t, g, g.Seats[0].ID, game.Card{Name: c.name, OracleID: c.oracle, TypeLine: "Legendary Creature — Spirit", Power: 3, Toughness: 3})
		if got := effectstest.CounterCount(g, id, "divinity"); got != 0 {
			t.Errorf("%s: %d counters without being cast", c.name, got)
		}
		if effectstest.EffectiveAbilitiesContain(t, g, id, "indestructible") {
			t.Errorf("%s: indestructible without a counter", c.name)
		}
		if err := g.ActivateCatalogAbility(g.Seats[0].ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
			t.Errorf("%s: activated with no counter to remove", c.name)
		}
	}
}

func TestD114CleansingFireDestroysEveryOtherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	rock := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	id := d114CastMyojin(t, g, "Myojin of Cleansing Fire", d114Fire, "{5}{W}{W}{W}", "W", 4, 6)
	d114Activate(t, g, id)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("another creature survived")
	}
	if !g.Battlefield.Contains(id) || !g.Battlefield.Contains(rock) {
		t.Error("the Myojin or a noncreature permanent was destroyed")
	}
}

func TestD114InfiniteRageDestroysEveryLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Permanent(g, me.ID, "My Land", "Land")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Land", "Land")
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	id := d114CastMyojin(t, g, "Myojin of Infinite Rage", d114Rage, "{7}{R}{R}{R}", "R", 7, 4)
	d114Activate(t, g, id)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("a land survived")
	}
	if !g.Battlefield.Contains(bear) || !g.Battlefield.Contains(id) {
		t.Error("a nonland permanent was destroyed")
	}
}

func TestD114LifesWebPutsAnyNumberOfCreatureCardsFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := d114CastMyojin(t, g, "Myojin of Life's Web", d114Web, "{6}{G}{G}{G}", "G", 8, 8)
	a := effectstest.PushHandCardOfType(me, "Bear A", "Creature — Bear")
	b := effectstest.PushHandCardOfType(me, "Bear B", "Creature — Bear")
	sorcery := effectstest.PushHandCardOfType(me, "A Sorcery", "Sorcery")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no put-from-hand prompt")
	}
	if !effectstest.HasID(pick.ChooseCards, a) || !effectstest.HasID(pick.ChooseCards, b) || effectstest.HasID(pick.ChooseCards, sorcery) {
		t.Errorf("offered %v; want the creature cards only", pick.ChooseCards)
	}
	if pick.ChooseMin != 0 {
		t.Errorf("min %d, want 0 (any number)", pick.ChooseMin)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(a) || !g.Battlefield.Contains(b) || !me.Hand.Contains(sorcery) {
		t.Error("exactly the chosen creature cards should have entered")
	}
}

func TestD114SeeingWindsDrawsForEachPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedLibrary(me, "L1", "L2", "L3", "L4", "L5", "L6", "L7", "L8")
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Permanent(g, me.ID, "Ring", "Artifact")
	effectstest.B12Permanent(g, opp.ID, "Theirs", "Artifact")
	id := d114CastMyojin(t, g, "Myojin of Seeing Winds", d114Winds, "{7}{U}{U}{U}", "U", 3, 3)
	hand := me.Hand.Size()
	d114Activate(t, g, id)
	// Bear, Ring and the Myojin when the ability resolves.
	if got := me.Hand.Size(); got != hand+3 {
		t.Errorf("hand %d → %d, want +3", hand, got)
	}
}

func TestD114MysticRestraintsTapsAndLocksTheCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Bear", 2, 2)
	effectstest.Enchant(t, g, "Mystic Restraints", d114Restrain, foe)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, foe); !c.Tapped {
		t.Fatal("the enchanted creature is not tapped")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if c, _ := effectstest.BattlefieldCard(g, foe); !c.Tapped {
		t.Error("the creature untapped in its controller's untap step")
	}
}

func TestD114NagaoPumpsEverySamuraiYouControlWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	nagao := effectstest.B12Push(g, me.ID, "Nagao, Bound by Honor", "Legendary Creature — Human Samurai", d114Nagao, 3, 3)
	samurai := effectstest.B12Creature(g, me.ID, "Friend", "Creature — Human Samurai", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	foe := effectstest.B12Creature(g, opp.ID, "Foe Samurai", "Creature — Human Samurai", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, nagao)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{nagao: 4, samurai: 3, bear: 2, foe: 2} {
		if p, _ := effectstest.EffectivePTOf(t, g, id); p != want {
			t.Errorf("power %d, want %d", p, want)
		}
	}
}

func TestD114NezumiCutthroatHasFearAndCantBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Nezumi Cutthroat", "Creature — Rat Warrior", d114Cutthr, 2, 1)
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "fear") {
		t.Error("no fear")
	}
	effectstest.AssertRestrictions(t, g, id, game.CantBlock)
}

func TestD114NezumiRoninIsAThreeOneBushido(t *testing.T) {
	spec, _ := effects.Lookup(d114Ronin)
	if len(spec.Triggered) != 1 {
		t.Errorf("%d triggers, want Bushido's one", len(spec.Triggered))
	}
}

func TestD114NightOfSoulsBetrayalShrinksEveryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 3, 3)
	effectstest.PushCatalogPermanent(g, me.ID, "Night of Souls' Betrayal", "Legendary Enchantment", d114Night, false)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 1 || tough != 1 {
		t.Errorf("my creature is %d/%d, want 1/1", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("their creature is %d/%d, want 2/2", p, tough)
	}
}

func TestD114NightDealingsCountsDamageAndTutorsByManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dealings := effectstest.B12Push(g, me.ID, "Night Dealings", "Enchantment", d114Dealings, 0, 0)
	source := effectstest.P2Tough(g, me.ID, "Source")
	theirs := effectstest.P2Tough(g, opp.ID, "Their Guy")
	effectstest.P2Ping(t, g, source, theirs, 2) // a creature: no counters
	effectstest.P2Ping(t, g, source, me.ID, 2)  // yourself: no counters
	effectstest.P2Ping(t, g, source, opp.ID, 3) // another player: that many
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, dealings, "theft"); got != 3 {
		t.Fatalf("%d theft counters, want 3", got)
	}
	g.WithWriteLock(func() {
		me.Library.Cards = nil
		for _, c := range []game.Card{
			{Name: "Two Drop", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
			{Name: "Three Drop", TypeLine: "Sorcery", ManaCost: "{2}{R}"},
			{Name: "Forest", TypeLine: "Basic Land — Forest"},
		} {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
			me.Library.PushTop(c)
		}
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "BBBB")
	if err := g.ActivateCatalogAbility(me.ID, dealings, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{dealings}, CounterCounts: []int{2}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, dealings, "theft"); got != 1 {
		t.Errorf("%d theft counters left, want 1", got)
	}
	search := effectstest.SearchPromptFor(g, me.ID)
	if search == nil {
		t.Fatal("no search prompt")
	}
	if len(search.SearchCards) != 1 {
		t.Errorf("%d candidates, want only the one nonland card with mana value 2", len(search.SearchCards))
	}
}
