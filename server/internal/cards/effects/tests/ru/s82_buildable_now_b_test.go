package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 "buildable now" group, second half (#5458). See
// s82_buildable_now_a_test.go for the oracle IDs.

// bnDamage deals n noncombat damage from source to a creature or a player.
func bnDamage(g *game.Game, source, target uuid.UUID, n int) {
	g.WithWriteLock(func() {
		if g.PlayerByIDForEffect(target) != nil {
			_ = g.DealDamageToPlayerForEffect(source, target, n)
			return
		}
		_ = g.DealDamageToCreatureForEffect(source, target, n)
	})
	g.RunStateChecksForTest()
}

// --- Mind Grind -------------------------------------------------------------

// bnLibrary replaces a library with the given cards, listed bottom to top.
func bnLibrary(g *game.Game, p *game.Player, cards ...game.Card) {
	g.WithWriteLock(func() {
		p.Library.Cards = nil
		for _, c := range cards {
			c.InstanceID = uuid.New()
			c.Owner, c.Controller = p.ID, p.ID
			p.Library.PushTop(c)
		}
	})
}

func bnSpellCard(name string) game.Card { return game.Card{Name: name, TypeLine: "Sorcery"} }
func bnLandCard(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Basic Land — Forest"}
}

func TestBuildableNowMindGrindMillsEachOpponentUntilXLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	for _, p := range g.Seats {
		bnLibrary(g, p, bnSpellCard("Keep A"), bnLandCard("Keep Land"), bnSpellCard("Mid"), bnLandCard("Land 2"), bnSpellCard("Top Spell"), bnLandCard("Land 1"))
	}
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Mind Grind", "Sorcery", "{X}{U}{B}", bnMindGrind, game.CastSpellParams{Strict: true, XValue: 2})
	graves := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		graves[p.ID] = p.Graveyard.Size()
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.ID == me.ID {
			if p.Library.Size() != 6 {
				t.Errorf("the caster's library is %d, want 6 (untouched)", p.Library.Size())
			}
			continue
		}
		if got := p.Library.Size(); got != 3 {
			t.Errorf("%s's library is %d, want 3 (three cards revealed up to the second land)", p.Name, got)
		}
		if got := p.Graveyard.Size() - graves[p.ID]; got != 3 {
			t.Errorf("%s's graveyard gained %d, want 3", p.Name, got)
		}
	}
}

func TestBuildableNowMindGrindMillsAWholeLibraryShortOfXLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bnLibrary(g, opp, bnSpellCard("A"), bnLandCard("Only Land"), bnSpellCard("B"))
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.FillPool(me, 5)
	effectstest.CastFromHandForTest(t, g, me, "Mind Grind", "Sorcery", "{X}{U}{B}", bnMindGrind, game.CastSpellParams{Strict: true, XValue: 5})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Library.Size() != 0 {
		t.Errorf("library is %d, want 0 (fewer than X lands: every card revealed and milled)", opp.Library.Size())
	}
}

func TestBuildableNowMindGrindRefusesXOfZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	id := effectstest.HandCardOf(g, me, "Mind Grind", "Sorcery", "{X}{U}{B}", bnMindGrind)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPoolColored(me, "B", 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 0}); err == nil {
		t.Fatal("cast with X = 0")
	}
	effectstest.FillPool(me, 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 1}); err != nil {
		t.Fatalf("cast with X = 1: %v", err)
	}
}

// --- Soul Diviner -----------------------------------------------------------

func TestBuildableNowSoulDivinerRemovesACounterFromAnyOfYourPermanentsAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bnFill(g, me, 3)
	diviner := effectstest.B31Push(g, me.ID, "Soul Diviner", "Creature — Zombie Wizard", bnSoulDiviner, "{U}{B}", 2, 3, "U", "B")
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	ench := effectstest.PushPermanentForTest(g, me.ID, "Odd Enchantment", "", "Enchantment")
	effectstest.SetCounters(g, land, map[string]int{"charge": 1})
	effectstest.SetCounters(g, theirs, map[string]int{game.CounterPlusOne: 1})
	effectstest.SetCounters(g, ench, map[string]int{"charge": 1})
	if err := g.ActivateCatalogAbility(me.ID, diviner, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{theirs}, CounterKind: game.CounterPlusOne}); err == nil {
		t.Fatal("removed a counter from an opponent's creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, diviner, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{ench}, CounterKind: "charge"}); err == nil {
		t.Fatal("removed a counter from an enchantment")
	}
	if effectstest.B16Tapped(t, g, diviner) {
		t.Fatal("a refused activation tapped the Diviner")
	}
	before := me.Hand.Size()
	effectstest.B16Activate(t, g, me.ID, diviner, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{land}, CounterKind: "charge"})
	if got := effectstest.CounterCount(g, land, "charge"); got != 0 {
		t.Errorf("charge counters on the land: %d, want 0", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d", got, before+1)
	}
	if !effectstest.B16Tapped(t, g, diviner) {
		t.Error("the {T} was not paid")
	}
}

func TestBuildableNowSoulDivinerCanSpendItsOwnCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 3)
	diviner := effectstest.B31Push(g, me.ID, "Soul Diviner", "Creature — Zombie Wizard", bnSoulDiviner, "{U}{B}", 2, 3, "U", "B")
	effectstest.SetCounters(g, diviner, map[string]int{game.CounterPlusOne: 1})
	effectstest.B16Activate(t, g, me.ID, diviner, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{diviner}, CounterKind: game.CounterPlusOne})
	if got := effectstest.CounterCount(g, diviner, game.CounterPlusOne); got != 0 {
		t.Errorf("+1/+1 counters on the Diviner: %d, want 0", got)
	}
}

func TestBuildableNowSoulDivinerWithNoCountersCannotActivate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	diviner := effectstest.B31Push(g, me.ID, "Soul Diviner", "Creature — Zombie Wizard", bnSoulDiviner, "{U}{B}", 2, 3, "U", "B")
	if err := g.ActivateCatalogAbility(me.ID, diviner, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with no counter to remove")
	}
}

// --- Hatchet Bully ----------------------------------------------------------

func TestBuildableNowHatchetBullyBlightsACreatureAndDealsTwoDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bully := effectstest.B12Push(g, me.ID, "Hatchet Bully", "Creature — Goblin Warrior", bnHatchetBully, 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPool(me, 2)
	effectstest.B16Activate(t, g, me.ID, bully, 0, game.ActivateAbilityParams{Strict: true, BlightIDs: []uuid.UUID{bear}, Targets: effectstest.CardRefs(theirs)})
	if got := effectstest.MinusCounters(g, bear); got != 1 {
		t.Errorf("-1/-1 counters on the chosen creature: %d, want 1 (paid as a cost)", got)
	}
	if !effectstest.B16Tapped(t, g, bully) {
		t.Error("the {T} was not paid")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the 2/2 survived two damage")
	}
}

func TestBuildableNowHatchetBullyHitsAPlayerAndMayBlightItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bully := effectstest.B12Push(g, me.ID, "Hatchet Bully", "Creature — Goblin Warrior", bnHatchetBully, 3, 3)
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPool(me, 2)
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, bully, 0, game.ActivateAbilityParams{Strict: true, BlightIDs: []uuid.UUID{bully}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("life %d, want %d", opp.Life, life-2)
	}
	if got := effectstest.MinusCounters(g, bully); got != 1 {
		t.Errorf("-1/-1 counters on the Bully: %d, want 1", got)
	}
}

func TestBuildableNowHatchetBullyRefusesAnActivationItCannotPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bully := effectstest.B12Push(g, me.ID, "Hatchet Bully", "Creature — Goblin Warrior", bnHatchetBully, 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, bully, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(theirs)}); err == nil {
		t.Error("activated without naming a creature to take the -1/-1 counter")
	}
	if err := g.ActivateCatalogAbility(me.ID, bully, 0, game.ActivateAbilityParams{Strict: true, BlightIDs: []uuid.UUID{theirs}, Targets: effectstest.CardRefs(theirs)}); err == nil {
		t.Error("blighted an opponent's creature")
	}
	if effectstest.B16Tapped(t, g, bully) || effectstest.MinusCounters(g, theirs) != 0 {
		t.Error("a refused activation paid part of its cost")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, bully, 0, game.ActivateAbilityParams{Strict: true, BlightIDs: []uuid.UUID{bully}, Targets: effectstest.CardRefs(theirs)}); err == nil {
		t.Error("activated for {1} instead of {2}{R}")
	}
}

// --- Wandering Mage ---------------------------------------------------------

func TestBuildableNowWanderingMageWhiteShieldPreventsTwoToACreatureAndCostsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mage := effectstest.B12Push(g, me.ID, "Wandering Mage", "Creature — Human Cleric Wizard", bnWanderingMage, 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "W", 1)
	life := me.Life
	effectstest.B16Activate(t, g, me.ID, mage, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	if me.Life != life-1 {
		t.Errorf("life %d, want %d (pay 1 life)", me.Life, life-1)
	}
	effectstest.PassPriorityAroundTable(t, g)
	bnDamage(g, src, bear, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the 2/2 died to 2 damage with the next 2 prevented")
	}
	bnDamage(g, src, bear, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the shield stopped a second 2 damage")
	}
}

func TestBuildableNowWanderingMageBlueShieldOnlyTargetsClericsAndWizards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	mage := effectstest.B12Push(g, me.ID, "Wandering Mage", "Creature — Human Cleric Wizard", bnWanderingMage, 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wizard := effectstest.B12Creature(g, me.ID, "Apprentice", "Creature — Human Wizard", 1, 1)
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.ActivateCatalogAbility(me.ID, mage, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("targeted a Bear with the Cleric-or-Wizard shield")
	}
	effectstest.B16Activate(t, g, me.ID, mage, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(wizard)})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.ManaPool.Total(); got != 1 {
		t.Errorf("%d mana left, want 1 (only the {U} activation was paid)", got)
	}
}

func TestBuildableNowWanderingMageBlackShieldBlightsAndProtectsAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mage := effectstest.B12Push(g, me.ID, "Wandering Mage", "Creature — Human Cleric Wizard", bnWanderingMage, 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.B16Activate(t, g, me.ID, mage, 2, game.ActivateAbilityParams{Strict: true, BlightIDs: []uuid.UUID{bear}, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}})
	if got := effectstest.MinusCounters(g, bear); got != 1 {
		t.Errorf("-1/-1 counters on the chosen creature: %d, want 1", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	bnDamage(g, src, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("life %d, want %d (the next 2 damage prevented)", me.Life, life)
	}
}

func TestBuildableNowWanderingMageRefusesWhatItCannotPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	mage := effectstest.B12Push(g, me.ID, "Wandering Mage", "Creature — Human Cleric Wizard", bnWanderingMage, 0, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, mage, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("activated the {W} ability with an empty pool")
	}
	effectstest.FillPoolColored(me, "B", 1)
	if err := g.ActivateCatalogAbility(me.ID, mage, 2, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}}); err == nil {
		t.Error("activated the {B} ability without naming a creature to blight")
	}
}

// --- Probe ------------------------------------------------------------------

func TestBuildableNowProbeUnkickedDrawsThreeAndDiscardsTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	bnFill(g, me, 6)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 2)
	effectstest.CastFromHandForTest(t, g, me, "Probe", "Sorcery", "{2}{U}", bnProbe, game.CastSpellParams{Strict: true})
	before, grave := me.Hand.Size(), me.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	pc := effectstest.DiscardChoiceFor(g, me.ID)
	if pc == nil {
		t.Fatalf("no discard prompt for the caster: %+v", g.PendingChoices)
	}
	if got := me.Hand.Size(); got != before+3 {
		t.Errorf("hand %d, want %d after drawing three", got, before+3)
	}
	hand := me.Hand.Cards
	effectstest.AnswerDiscard(t, g, me.ID, hand[0].InstanceID, hand[1].InstanceID)
	if got := me.Graveyard.Size(); got != grave+3 {
		t.Errorf("graveyard %d, want %d (the spell and the two discards)", got, grave+3)
	}
}

func TestBuildableNowProbeUnkickedHasNoTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := effectstest.HandCardOf(g, me, "Probe", "Sorcery", "{2}{U}", bnProbe)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 2)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err == nil {
		t.Fatal("an unkicked Probe accepted a target")
	}
}

func TestBuildableNowProbeKickedNeedsATargetAndMakesThemDiscardTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bnFill(g, me, 6)
	id := effectstest.HandCardOf(g, me, "Probe", "Sorcery", "{2}{U}", bnProbe)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.FillPool(me, 3)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err == nil {
		t.Fatal("a kicked Probe was cast without its target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("kicked cast: %v", err)
	}
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	var held []uuid.UUID
	for i := 0; i < 3; i++ {
		held = append(held, effectstest.HandCardForTest(opp, "Held", "Creature — Bear", ""))
	}
	effectstest.PassPriorityAroundTable(t, g)
	mine := effectstest.DiscardChoiceFor(g, me.ID)
	if mine == nil {
		t.Fatalf("no discard prompt for the caster: %+v", g.PendingChoices)
	}
	hand := me.Hand.Cards
	effectstest.AnswerDiscard(t, g, me.ID, hand[0].InstanceID, hand[1].InstanceID)
	effectstest.AnswerDiscard(t, g, opp.ID, held[0], held[1])
	if opp.Hand.Size() != 1 {
		t.Errorf("the target's hand is %d, want 1 after discarding two of three", opp.Hand.Size())
	}
}

// --- Soul Foundry -----------------------------------------------------------

func TestBuildableNowSoulFoundryImprintsACreatureAndCopiesItForItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	bear := effectstest.HandCardOf(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "")
	notCreature := effectstest.HandCardOf(g, me, "Shock", "Instant", "{R}", "")
	foundry := effectstest.HandCardOf(g, me, "Soul Foundry", "Artifact", "{4}", bnSoulFoundry)
	effectstest.FillPool(me, 4)
	if err := g.CastSpell(me.ID, foundry, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChooseCardsFor(g, me.ID)
	if prompt == nil {
		t.Fatalf("no imprint prompt: %+v", g.PendingChoices)
	}
	if effectstest.HasID(prompt.ChooseCards, notCreature) || !effectstest.HasID(prompt.ChooseCards, bear) {
		t.Errorf("offered %v, want only the creature card", prompt.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) {
		t.Fatal("the creature card was not exiled")
	}
	price, err := g.PriceActivation(me.ID, foundry, 0, nil)
	if err != nil {
		t.Fatalf("PriceActivation: %v", err)
	}
	if price.Ability.Cost.DemandsX() || price.Total.String() != "{2}" {
		t.Fatalf("priced at %s (X asked: %v), want {2}", price.Total.String(), price.Ability.Cost.DemandsX())
	}
	effectstest.FloatForTest(g, me, "C")
	if err := g.ActivateCatalogAbility(me.ID, foundry, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("one mana paid a {2} cost")
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, foundry, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate for {2}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	tokens := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grizzly Bears" && c.IsToken() && c.Controller == me.ID {
			tokens++
		}
	}
	if tokens != 1 || !g.Exile.Contains(bear) {
		t.Errorf("%d token copies (want 1), card still in exile: %v", tokens, g.Exile.Contains(bear))
	}
}

func TestBuildableNowSoulFoundryWithNothingImprintedMakesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	foundry := effectstest.PushPermanentForTest(g, me.ID, "Soul Foundry", bnSoulFoundry, "Artifact")
	before := len(g.Battlefield.Cards)
	if err := g.ActivateCatalogAbility(me.ID, foundry, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with nothing imprinted: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.Battlefield.Cards) != before {
		t.Error("a token appeared with nothing imprinted")
	}
}

// --- Rowen ------------------------------------------------------------------

// bnOpponentsTurn walks to the opponent's precombat main phase, so that
// nothing has been drawn by the first player yet this turn.
func bnOpponentsTurn(t *testing.T, g *game.Game) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if g.Turn.ActiveSeat == 1 && g.Turn.Step == game.StepPrecombatMain {
			return
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	t.Fatal("never reached the opponent's main phase")
}

func TestBuildableNowRowenRevealingABasicLandDrawsACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushPermanentForTest(g, me.ID, "Rowen", bnRowen, "Enchantment")
	bnOpponentsTurn(t, g)
	effectstest.SeedLibraryTop(me, "Bonus", "Sorcery", "{1}")
	effectstest.PushLibraryTyped(me, "Forest", "Basic Land — Forest")
	before := me.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+2 {
		t.Errorf("hand %d, want %d (the Forest and the extra card)", got, before+2)
	}
}

func TestBuildableNowRowenANonbasicFirstDrawDrawsNothingMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushPermanentForTest(g, me.ID, "Rowen", bnRowen, "Enchantment")
	bnOpponentsTurn(t, g)
	effectstest.SeedLibraryTop(me, "Bonus", "Sorcery", "{1}")
	effectstest.PushLibraryTyped(me, "Stomping Ground", "Land — Mountain Forest")
	before := me.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d", got, before+1)
	}
}

func TestBuildableNowRowenOnlyTheFirstCardDrawnEachTurnIsRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushPermanentForTest(g, me.ID, "Rowen", bnRowen, "Enchantment")
	bnOpponentsTurn(t, g)
	bnFill(g, me, 6)
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) }) // the first card, a nonland
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PushLibraryTyped(me, "Forest", "Basic Land — Forest")
	before := me.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) }) // the second: a basic land, not revealed
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d (the second card drawn is not revealed)", got, before+1)
	}
}

func TestBuildableNowRowenIgnoresAnOpponentsDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, me.ID, "Rowen", bnRowen, "Enchantment")
	bnOpponentsTurn(t, g)
	effectstest.PushLibraryTyped(opp, "Forest", "Basic Land — Forest")
	before := opp.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Hand.Size(); got != before+1 {
		t.Errorf("the opponent's hand is %d, want %d: Rowen reveals only its controller's draw", got, before+1)
	}
}

// --- God-Eternal Kefnet -----------------------------------------------------

func TestBuildableNowKefnetCopiesAnInstantRevealedAsTheFirstDrawAndCastsItForTwoLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "God-Eternal Kefnet", "Legendary Creature — Zombie God", bnKefnet, 4, 5)
	bnOpponentsTurn(t, g)
	effectstest.SeedLibraryTop(me, "Divination Variant", "Instant", "{3}{U}")
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	offer := effectstest.ResolutionCastFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no cast offer for the copy: %+v", g.PendingChoices)
	}
	var copyID uuid.UUID
	for _, id := range offer.DiscardOptions {
		if c, ok := effectstest.HandCardByID(g, me, id); ok && c.Name == "Divination Variant" {
			copyID = id
		}
	}
	if copyID == uuid.Nil {
		t.Fatalf("the offer %v names no copy of the revealed card in the hand (CR 707.12)", offer.DiscardOptions)
	}
	effectstest.FillPoolColored(me, "U", 1)
	if err := g.CastForResolutionChoice(me.ID, offer.ID, copyID, game.CastSpellParams{FromZone: "hand", Strict: true}); err == nil {
		t.Fatal("the copy was cast for {U} when it costs {1}{U}")
	}
	effectstest.FillPool(me, 1)
	if err := g.CastForResolutionChoice(me.ID, offer.ID, copyID, game.CastSpellParams{FromZone: "hand", Strict: true}); err != nil {
		t.Fatalf("cast the copy for {1}{U}: %v", err)
	}
}

func TestBuildableNowKefnetDecliningTheRevealCopiesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "God-Eternal Kefnet", "Legendary Creature — Zombie God", bnKefnet, 4, 5)
	bnOpponentsTurn(t, g)
	effectstest.SeedLibraryTop(me, "Divination Variant", "Instant", "{3}{U}")
	before := me.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d: a declined reveal copies nothing", got, before+1)
	}
	if effectstest.ResolutionCastFor(g, me.ID) != nil {
		t.Error("a cast offer opened after declining the reveal")
	}
}

func TestBuildableNowKefnetIgnoresALandAndALaterDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "God-Eternal Kefnet", "Legendary Creature — Zombie God", bnKefnet, 4, 5)
	bnOpponentsTurn(t, g)
	effectstest.SeedLibraryTop(me, "Divination Variant", "Instant", "{3}{U}")
	effectstest.PushLibraryTyped(me, "Forest", "Basic Land — Forest")
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) }) // the Forest is the first card drawn
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) }) // the instant is the second
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestConfirmFor(g, me.ID); c != nil {
		t.Errorf("a reveal prompt opened for a card that was not an instant or sorcery drawn first: %+v", c)
	}
}

func TestBuildableNowKefnetReturnsThirdFromTheTopWhenItDiesOrIsExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bnFill(g, me, 5)
	kefnet := effectstest.B12Push(g, me.ID, "God-Eternal Kefnet", "Legendary Creature — Zombie God", bnKefnet, 4, 5)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(kefnet) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Contains(kefnet) {
		t.Fatal("Kefnet should have left the graveyard")
	}
	names := effectstest.LibraryTopNames(me, 3)
	if len(names) != 3 || names[2] != "God-Eternal Kefnet" || names[0] == "God-Eternal Kefnet" {
		t.Errorf("third from the top, got %v", names)
	}
	again := effectstest.B12Push(g, me.ID, "God-Eternal Kefnet", "Legendary Creature — Zombie God", bnKefnet, 4, 5)
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(again) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(again) {
		t.Error("declining leaves Kefnet in exile")
	}
}

// --- Quicksilver Fountain ---------------------------------------------------

func TestBuildableNowQuicksilverFountainTheUpkeepPlayerFloodsOneOfTheirNonIslandLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	owner, upkeep := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, owner.ID, "Quicksilver Fountain", bnQuicksilver, "Artifact")
	forest := effectstest.PushPermanentForTest(g, upkeep.ID, "Forest", "", "Basic Land — Forest")
	island := effectstest.PushPermanentForTest(g, upkeep.ID, "Island", "", "Basic Land — Island")
	ownersForest := effectstest.PushPermanentForTest(g, owner.ID, "Forest", "", "Basic Land — Forest")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	ch := effectstest.PickTargetPrompt(t, g)
	if ch.Chooser != upkeep.ID {
		t.Fatalf("the prompt is for %s, want the upkeep player", ch.Chooser)
	}
	if effectstest.HasID(ch.PickTargetCards, island) || effectstest.HasID(ch.PickTargetCards, ownersForest) || !effectstest.HasID(ch.PickTargetCards, forest) {
		t.Fatalf("offered %v, want only the upkeep player's non-Island land", ch.PickTargetCards)
	}
	if err := g.ResolvePickTarget(ch.ID, upkeep.ID, game.TargetRef{Kind: game.TargetCard, ID: ownersForest}); err == nil {
		t.Fatal("a land the upkeep player does not control was accepted")
	}
	if err := g.ResolvePickTarget(ch.ID, upkeep.ID, game.TargetRef{Kind: game.TargetCard, ID: forest}); err != nil {
		t.Fatalf("picking the Forest: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, forest, "flood"); got != 1 {
		t.Fatalf("flood counters on the Forest: %d, want 1", got)
	}
	c, _ := effectstest.BattlefieldCard(g, forest)
	if !c.HasSubtype("Island") || c.HasSubtype("Forest") {
		t.Errorf("type line %q: the flooded land should be an Island and no longer a Forest (CR 305.7)", c.TypeLine)
	}
}

func TestBuildableNowQuicksilverFountainRemovesEveryFloodCounterOnceAllLandsAreIslands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	owner, upkeep := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, owner.ID, "Quicksilver Fountain", bnQuicksilver, "Artifact")
	forest := effectstest.PushPermanentForTest(g, upkeep.ID, "Forest", "", "Basic Land — Forest")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, upkeep.ID, game.TargetRef{Kind: game.TargetCard, ID: forest}); err != nil {
		t.Fatalf("picking the Forest: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, forest, "flood"); got != 1 {
		t.Fatalf("flood counters on the Forest: %d, want 1", got)
	}
	for i := 0; i < 64 && effectstest.CounterCount(g, forest, "flood") > 0; i++ {
		if g.Turn.Step == game.StepEnd {
			effectstest.PassPriorityAroundTable(t, g)
			break
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, forest, "flood"); got != 0 {
		t.Errorf("flood counters left: %d, want 0 (every land is an Island)", got)
	}
	c, _ := effectstest.BattlefieldCard(g, forest)
	if c.HasSubtype("Island") || !c.HasSubtype("Forest") {
		t.Errorf("type line %q: with no flood counter the land is a Forest again", c.TypeLine)
	}
}

func TestBuildableNowQuicksilverFountainDoesNothingWithNoNonIslandLandToFlood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	owner, upkeep := g.Seats[0], g.Seats[1]
	effectstest.PushPermanentForTest(g, owner.ID, "Quicksilver Fountain", bnQuicksilver, "Artifact")
	effectstest.PushPermanentForTest(g, upkeep.ID, "Island", "", "Basic Land — Island")
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if p := effectstest.LatestPickTarget(g, upkeep.ID); p != nil {
		t.Fatalf("the upkeep player was asked for a target with no eligible land: %+v", p)
	}
}

// --- Earthlore --------------------------------------------------------------

func bnAuraOnLand(g *game.Game, owner, land uuid.UUID, name, oracle string) uuid.UUID {
	return effectstest.Cmdr2B19Attach(g, owner, land, name, oracle)
}

// bnEarthloreTable is the active player's Attacker attacking the other seat,
// who owns a Forest enchanted by Earthlore and two creatures, and the table
// at the declare blockers step with that Forest's owner to declare.
func bnEarthloreTable(t *testing.T) (g *game.Game, def *game.Player, land, aura, blocker, idle, attacker uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	def = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land = effectstest.PushPermanentForTest(g, def.ID, "Forest", "", "Basic Land — Forest")
	aura = bnAuraOnLand(g, def.ID, land, "Earthlore", bnEarthlore)
	blocker = effectstest.B12Creature(g, def.ID, "Blocker", "Creature — Bear", 2, 2)
	idle = effectstest.B12Creature(g, def.ID, "Idle", "Creature — Bear", 2, 2)
	attacker = effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.ReqToBlockers(t, g, attacker)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	return g, def, land, aura, blocker, idle, attacker
}

func TestBuildableNowEarthloreTapsTheEnchantedLandToPumpABlockingCreature(t *testing.T) {
	g, def, land, aura, blocker, idle, attacker := bnEarthloreTable(t)
	if err := g.ActivateCatalogAbility(def.ID, aura, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{land}, Targets: effectstest.CardRefs(idle)}); err == nil {
		t.Fatal("targeted a creature that is not blocking")
	}
	if err := g.ActivateCatalogAbility(def.ID, aura, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{land}, Targets: effectstest.CardRefs(attacker)}); err == nil {
		t.Fatal("targeted the attacking creature")
	}
	if effectstest.AlliTapped(t, g, land) {
		t.Fatal("a refused activation tapped the land")
	}
	effectstest.B16Activate(t, g, def.ID, aura, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{land}, Targets: effectstest.CardRefs(blocker)})
	if !effectstest.AlliTapped(t, g, land) {
		t.Error("the enchanted land was not tapped as the cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, blocker); p != 3 || tough != 4 {
		t.Errorf("the blocker is %d/%d, want 3/4", p, tough)
	}
}

func TestBuildableNowEarthloreCannotBeActivatedWithATappedLand(t *testing.T) {
	g, def, land, aura, blocker, _, _ := bnEarthloreTable(t)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(land) })
	if err := g.ActivateCatalogAbility(def.ID, aura, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{land}, Targets: effectstest.CardRefs(blocker)}); err == nil {
		t.Fatal("activated with the enchanted land tapped")
	}
}

// --- Tourach's Gate ---------------------------------------------------------

func TestBuildableNowTourachsGateSacrificesAThrullForThreeTimeCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	land := effectstest.PushPermanentForTest(g, me.ID, "Swamp", "", "Basic Land — Swamp")
	gate := bnAuraOnLand(g, me.ID, land, "Tourach's Gate", bnTourachsGate)
	thrull := effectstest.B12Creature(g, me.ID, "Thrull", "Creature — Thrull", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, gate, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("sacrificed a Bear for a Thrull cost")
	}
	effectstest.B16Activate(t, g, me.ID, gate, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{thrull}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(thrull) {
		t.Error("the Thrull was not sacrificed")
	}
	if got := effectstest.CounterCount(g, gate, game.CounterTime); got != 3 {
		t.Errorf("time counters: %d, want 3", got)
	}
}

func TestBuildableNowTourachsGateLosesACounterEachUpkeepAndIsSacrificedAtNone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushPermanentForTest(g, me.ID, "Swamp", "", "Basic Land — Swamp")
	gate := bnAuraOnLand(g, me.ID, land, "Tourach's Gate", bnTourachsGate)
	effectstest.SetCounters(g, gate, map[string]int{game.CounterTime: 2})
	for i := 0; i < 64 && g.Turn.ActiveSeat != 1; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, gate, game.CounterTime); got != 1 {
		t.Fatalf("time counters after the first upkeep: %d, want 1", got)
	}
	if !g.Battlefield.Contains(gate) {
		t.Fatal("the Aura was sacrificed with a counter left")
	}
	for i := 0; i < 64 && g.Turn.ActiveSeat != 1; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(gate) {
		t.Error("the Aura survived its last time counter being removed")
	}
}

func TestBuildableNowTourachsGateTapsTheLandToGiveAttackersPlusTwoMinusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := bnMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	land := effectstest.PushPermanentForTest(g, me.ID, "Swamp", "", "Basic Land — Swamp")
	gate := bnAuraOnLand(g, me.ID, land, "Tourach's Gate", bnTourachsGate)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Attacker", "Creature — Bear", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, attacker)
	effectstest.B16Activate(t, g, me.ID, gate, 1, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{land}})
	if !effectstest.AlliTapped(t, g, land) {
		t.Error("the enchanted land was not tapped as the cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, attacker); p != 4 || tough != 1 {
		t.Errorf("the attacker is %d/%d, want 4/1", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, idle); p != 2 || tough != 2 {
		t.Errorf("the idle creature is %d/%d, want 2/2", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("the opponent's creature is %d/%d, want 2/2", p, tough)
	}
	if err := g.ActivateCatalogAbility(me.ID, gate, 1, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{land}}); err == nil {
		t.Error("activated again with the enchanted land tapped")
	}
}
