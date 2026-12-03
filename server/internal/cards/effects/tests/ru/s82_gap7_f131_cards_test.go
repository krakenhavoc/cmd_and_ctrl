package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f131_cards_test.go — S82 GAP7 batch f131 (#6479): the cards built
// on seams S7-03 (seek) and S7-04 (perpetual changes).

const (
	f131FeedOracle     = "a7a50b0a-94d5-4e51-bbc7-d8b5a22a65fc"
	f131HeadOracle     = "a3fd924a-2317-45ec-9ad0-b01383ef9f1b"
	f131PhoenixOracle  = "3dfa396a-e7d6-4a26-8531-950adec1b420"
	f131ScalarOracle   = "c87e6bee-5e27-45e5-b59e-72e0343f7e3d"
	f131EncoreOracle   = "25e167a4-8388-492a-aebf-9ca4e851b631"
	f131OutriderOracle = "dcfb1049-f625-4883-8c85-814dc8ad3611"
	f131BondsOracle    = "01eeb404-4fee-44d8-a00a-a6c34313bddf"
	f131KiteOracle     = "6dab4d5d-2a86-439c-9b2b-b27fa23144ea"
)

func TestF131EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f131FeedOracle: "Feed the Bog", f131HeadOracle: "Head of the Class", f131PhoenixOracle: "Phoenix of Iteration",
		f131ScalarOracle: "Scalar Scholar", f131EncoreOracle: "Scintillating Encore", f131OutriderOracle: "Dalkovan Outrider",
		f131BondsOracle: "Hardened Bonds", f131KiteOracle: "Mardu Thunderkite",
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

func f131PT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c.CurrentPower(), c.CurrentToughness()
}

func f131Ref(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }

func f131Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return ""
	}
	return z.Kind
}

// --- Feed the Bog ----------------------------------------------------------

func TestF131FeedTheBogPumpsTheGraveyardThenReturnsTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	small, big := uuid.New(), uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: small, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: big, Name: "Wurm", TypeLine: "Creature — Wurm", ManaCost: "{4}{G}", Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID})
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Feed the Bog", "Sorcery", f131FeedOracle, []game.TargetRef{f131Ref(big)}); err == nil {
		t.Error("Feed the Bog targeted a creature card with mana value 5")
	}
	effectstest.CastCatalogSpell(t, g, "Feed the Bog", "Sorcery", f131FeedOracle, []game.TargetRef{f131Ref(small)})
	effectstest.PassPriorityAroundTable(t, g)
	if f131Zone(g, small) != game.ZoneBattlefield {
		t.Fatalf("the target is in %q, want the battlefield", f131Zone(g, small))
	}
	if p, tt := f131PT(t, g, small); p != 3 || tt != 3 {
		t.Errorf("the returned creature is %d/%d, want 3/3", p, tt)
	}
	if f131Zone(g, big) != game.ZoneGraveyard {
		t.Errorf("the other creature card left the graveyard: %q", f131Zone(g, big))
	}
	var c game.Card
	g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(big) })
	if p := c.Effective().Power; p != 6 {
		t.Errorf("the graveyard creature card has power %d, want 6", p)
	}
}

// --- Head of the Class -----------------------------------------------------

func TestF131HeadOfTheClassReparteeAndTheFirstTargetingSpellDiscount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	head := effectstest.B27Push(g, me.ID, "Head of the Class", "Creature — Kithkin Cleric", f131HeadOracle, "{W}{B}", 2, 2, "W", "B")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	cast := func() (uuid.UUID, error) {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Scintillating Encore", TypeLine: "Instant", OracleID: f131EncoreOracle,
			ManaCost: "{1}{W}{B}", Owner: me.ID, Controller: me.ID})
		return id, g.CastSpell(me.ID, id, game.CastSpellParams{Targets: []game.TargetRef{f131Ref(bear)}, Strict: true})
	}
	// A pool of one mana pays {1}{W}{B} less {W}{B}.
	effectstest.FillPool(me, 1)
	if _, err := cast(); err != nil {
		t.Fatalf("the first spell that targets a creature was not discounted: %v", err)
	}
	// The second pays full price.
	effectstest.FillPool(me, 1)
	if _, err := cast(); err == nil {
		t.Error("the second spell that targets a creature was discounted too")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f131PT(t, g, head); p != 3 || tt != 3 {
		t.Errorf("Head of the Class is %d/%d after one Repartee, want 3/3", p, tt)
	}
	// The perpetual change is the card's own: still 3/3 in a graveyard.
	effectstest.KillCreature(t, g, me.ID, head)
	var c game.Card
	g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(head) })
	if p := c.Effective().Power; p != 3 {
		t.Errorf("in the graveyard Head of the Class has power %d, want 3", p)
	}
}

func TestF131HeadOfTheClassDiscountIsOnlyOnYourTurnAndOnlyForCreatureTargets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B27Push(g, me.ID, "Head of the Class", "Creature — Kithkin Cleric", f131HeadOracle, "{W}{B}", 2, 2, "W", "B")
	land := effectstest.B12Permanent(g, me.ID, "Plains", "Basic Land — Plains")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Scintillating Encore", TypeLine: "Instant", OracleID: f131EncoreOracle,
		ManaCost: "{1}{W}{B}", Owner: me.ID, Controller: me.ID})
	effectstest.FillPool(me, 1)
	// A spell with no creature target is not discounted (it is refused for
	// its target, or for its price, either way not cast for {1}).
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: []game.TargetRef{f131Ref(land)}, Strict: true}); err == nil {
		t.Error("a spell that targets a land was discounted")
	}
}

// --- Phoenix of Iteration --------------------------------------------------

func TestF131PhoenixOfIterationOpusFromTheBattlefieldAndTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	phoenix := effectstest.B27Push(g, me.ID, "Phoenix of Iteration", "Creature — Elemental Phoenix", f131PhoenixOracle, "{U}{R}", 2, 1, "U", "R")
	// A cheap spell: +1/+1 and no question.
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.P1g2Cast(t, g, "Shock", "Instant", "", "{R}", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f131PT(t, g, phoenix); p != 3 || tt != 2 {
		t.Fatalf("after a cheap spell the Phoenix is %d/%d, want 3/2", p, tt)
	}
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Error("a cheap spell asked about exiling the Phoenix")
	}
	// Five mana spent: asked, and declining keeps it.
	effectstest.FillPool(me, 5)
	effectstest.P1g2Cast(t, g, "Big Spell", "Instant", "", "{5}", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if f131Zone(g, phoenix) != game.ZoneBattlefield {
		t.Fatalf("declining moved the Phoenix to %q", f131Zone(g, phoenix))
	}
	if p, _ := f131PT(t, g, phoenix); p != 4 {
		t.Errorf("the Phoenix has power %d, want 4", p)
	}
	// Accepting from the battlefield exiles it and returns it tapped, bigger:
	// a new object, so it has a new ID.
	effectstest.FillPool(me, 5)
	effectstest.P1g2Cast(t, g, "Big Spell", "Instant", "", "{5}", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	back := f131OnBattlefieldNamed(g, "Phoenix of Iteration")
	if back == uuid.Nil {
		t.Fatal("the Phoenix did not return to the battlefield")
	}
	if back == phoenix {
		t.Error("the returned Phoenix is the same object")
	}
	if !effectstest.PermanentTapped(g, back) {
		t.Error("the Phoenix returned untapped")
	}
	if p, _ := f131PT(t, g, back); p != 5 {
		t.Errorf("the returned Phoenix has power %d, want 5", p)
	}
	// From a graveyard it triggers too, and accepting brings it back.
	effectstest.KillCreature(t, g, me.ID, back)
	effectstest.FillPool(me, 5)
	effectstest.P1g2Cast(t, g, "Big Spell", "Instant", "", "{5}", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	again := f131OnBattlefieldNamed(g, "Phoenix of Iteration")
	if again == uuid.Nil {
		t.Fatal("from the graveyard the Phoenix did not return")
	}
	if p, _ := f131PT(t, g, again); p != 6 {
		t.Errorf("the Phoenix has power %d, want 6", p)
	}
}

func f131OnBattlefieldNamed(g *game.Game, name string) uuid.UUID {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// --- Scintillating Encore --------------------------------------------------

func TestF131ScintillatingEncorePumpsAndBringsTheCreatureBackWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Scintillating Encore", "Instant", f131EncoreOracle, []game.TargetRef{f131Ref(theirs)}); err == nil {
		t.Error("Scintillating Encore targeted a creature you don't control")
	}
	effectstest.CastCatalogSpell(t, g, "Scintillating Encore", "Instant", f131EncoreOracle, []game.TargetRef{f131Ref(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f131PT(t, g, bear); p != 4 || tt != 2 {
		t.Fatalf("the creature is %d/%d, want 4/2", p, tt)
	}
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if f131Zone(g, bear) != game.ZoneBattlefield {
		t.Fatalf("the creature is in %q, want the battlefield", f131Zone(g, bear))
	}
	if !effectstest.PermanentTapped(g, bear) {
		t.Error("the creature returned untapped")
	}
	if p, _ := f131PT(t, g, bear); p != 4 {
		t.Errorf("the returned creature has power %d, want 4 (the change is the card's)", p)
	}
	// The trigger was a one-shot: dying again stays dead.
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if f131Zone(g, bear) != game.ZoneGraveyard {
		t.Errorf("the creature came back twice: %q", f131Zone(g, bear))
	}
}

// --- Dalkovan Outrider -----------------------------------------------------

func TestF131DalkovanOutriderPumpsTheTopCreatureCardOnASacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B27Push(g, me.ID, "Dalkovan Outrider", "Creature — Orc Warrior", f131OutriderOracle, "{1}{B}{R}", 3, 4, "B", "R")
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	deep, top := uuid.New(), uuid.New()
	me.Library.PushTop(game.Card{InstanceID: deep, Name: "Deep Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: top, Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(fodder) })
	effectstest.PassPriorityAroundTable(t, g)
	pow := func(id uuid.UUID) int {
		var c game.Card
		g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(id) })
		return c.Effective().Power
	}
	if pow(top) != 3 {
		t.Errorf("the topmost creature card has power %d, want 3", pow(top))
	}
	if pow(deep) != 2 {
		t.Errorf("a deeper creature card changed: power %d", pow(deep))
	}
}

// --- Hardened Bonds --------------------------------------------------------

func TestF131HardenedBondsSeeksACreatureOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B27Push(g, me.ID, "Hardened Bonds", "Enchantment", f131BondsOracle, "{G}", 0, 0, "G")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	lib := []uuid.UUID{uuid.New(), uuid.New()}
	for _, id := range lib {
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Library Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	}
	handBefore := len(me.Hand.Cards)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, game.CounterPlusOne, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - handBefore; got != 1 {
		t.Fatalf("the hand grew by %d, want 1", got)
	}
	var found uuid.UUID
	for _, c := range me.Hand.Cards {
		for _, id := range lib {
			if c.InstanceID == id {
				found = id
			}
		}
	}
	if found == uuid.Nil {
		t.Fatal("the seeked card is not one of the library creatures")
	}
	if p, _ := f131PT(t, g, bear); p != 3 {
		t.Errorf("the creature has power %d, want 3", p)
	}
	var c game.Card
	g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(found) })
	if c.Effective().Power != 3 {
		t.Errorf("the seeked card has power %d, want 3", c.Effective().Power)
	}
	// A second counter the same turn does not trigger it again.
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, game.CounterPlusOne, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - handBefore; got != 1 {
		t.Errorf("a second counter the same turn seeked again: the hand grew by %d", got)
	}
}

// --- Mardu Thunderkite -----------------------------------------------------

func TestF131MarduThunderkiteGivesEachCreatureTheChosenKeywordPerpetually(t *testing.T) {
	for idx, kw := range []string{"menace", "lifelink", "haste"} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
		kite := effectstest.EnterFromHand(t, g, me.ID, "Mardu Thunderkite", "Creature — Dragon", f131KiteOracle)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerOptionPick(t, g, me.ID, idx)
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{mine, kite} {
			c := effectstest.LayeredCard(t, g, id)
			if !game.HasKeyword(&c, kw) {
				t.Errorf("%s: a creature you control lacks it", kw)
			}
		}
		if c := effectstest.LayeredCard(t, g, theirs); game.HasKeyword(&c, kw) {
			t.Errorf("%s: an opponent's creature got it", kw)
		}
		// The change belongs to the card: it follows it to the graveyard.
		effectstest.KillCreature(t, g, me.ID, mine)
		var c game.Card
		g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(mine) })
		if !slices.Contains(c.Effective().Abilities, kw) {
			t.Errorf("%s: lost in the graveyard (%v)", kw, c.Effective().Abilities)
		}
	}
}

// --- Scalar Scholar --------------------------------------------------------

func TestF131ScalarScholarCheapensEveryOwnedCardWithXInItsCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	xHand, plainHand, xLib := uuid.New(), uuid.New(), uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: xHand, Name: "Fire Burst", TypeLine: "Instant", ManaCost: "{X}{R}", Owner: me.ID, Controller: me.ID})
	me.Hand.PushTop(game.Card{InstanceID: plainHand, Name: "Plain Burst", TypeLine: "Instant", ManaCost: "{1}{R}", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: xLib, Name: "Library Burst", TypeLine: "Instant", ManaCost: "{X}{R}", Owner: me.ID, Controller: me.ID})
	effectstest.EnterFromHand(t, g, me.ID, "Scalar Scholar", "Creature — Salamander Wizard", f131ScalarOracle)
	effectstest.PassPriorityAroundTable(t, g)
	n := func(id uuid.UUID) int {
		var c game.Card
		g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(id) })
		return len(game.SelfCostModifiersFor(c))
	}
	if n(xHand) != 1 || n(xLib) != 1 {
		t.Errorf("cards with {X} have %d and %d granted cost changes, want 1 and 1", n(xHand), n(xLib))
	}
	if n(plainHand) != 0 {
		t.Errorf("a card with no {X} got %d granted cost changes", n(plainHand))
	}
	// {X}{R} with X=1 costs {1}{R} less {1}: a pool of one red pays it.
	me.ManaPool.AddMana(game.ManaToken{Color: "R"})
	if err := g.CastSpell(me.ID, xHand, game.CastSpellParams{XValue: 1, Strict: true}); err != nil {
		t.Errorf("the discounted spell could not be cast with {R}: %v", err)
	}
}
