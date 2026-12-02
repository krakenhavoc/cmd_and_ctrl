package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d030_cards_test.go — S82 gap batch d030 (#5608): Scourge. Every test
// plays the real catalog entry through the engine.

const (
	d030SoulCollector = "7b7b3a34-13ff-45d4-ad0d-ac4bad9d0581"
	d030Thundercloud  = "24b44a35-496a-48e9-91ee-98b327d867e4"
	d030Bulvox        = "2cc63297-7eb9-422e-838c-a9260756d689"
	d030TrapDigger    = "91857f68-4b0e-4fdf-8782-74324b496648"
	d030TreetopScout  = "f62d4910-4547-43f6-909c-fc6a86ecc922"
	d030Infestation   = "1de91c79-e9e6-4e37-98ff-ed92fc89d4bc"
	d030Woodcloaker   = "92d17a26-bf73-4b62-b826-4cbe913d5c5e"
	d030Cutthroat     = "a0b6aa7d-a8cd-4af7-8fb2-d2fa0861e123"
)

func TestS82OldD030EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d030SoulCollector: "Soul Collector", d030Thundercloud: "Thundercloud Elemental", d030Bulvox: "Titanic Bulvox",
		d030TrapDigger: "Trap Digger", d030TreetopScout: "Treetop Scout", d030Infestation: "Uncontrolled Infestation",
		d030Woodcloaker: "Woodcloaker", d030Cutthroat: "Zombie Cutthroat",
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

func TestS82OldD030MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Soul Collector", d030SoulCollector, "{B}{B}{B}"},
		{"Titanic Bulvox", d030Bulvox, "{4}{G}{G}{G}"},
		{"Woodcloaker", d030Woodcloaker, "{2}{G}{G}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.cost || ac.ManaCost != effects.MorphCastCost {
			t.Errorf("%s: morph %+v, want face-up %s", tc.name, ac, tc.cost)
		}
	}
	ac := game.AlternativeCostByKey(d030Cutthroat, "morph")
	if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpPayLife != 5 || ac.FaceDown.FaceUpCost != "" || ac.ManaCost != effects.MorphCastCost {
		t.Errorf("Zombie Cutthroat: morph %+v, want pay 5 life", ac)
	}
}

func d030Main(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func d030CastFaceDown(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.CastWithAltCost(t, g, name, typeLine, oracle, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindCardAnywhere(t, g, id); !c.FaceDownIsPermanent() {
		t.Fatalf("%s did not enter face down", name)
	}
	return id
}

func TestS82OldD030ZombieCutthroatTurnsFaceUpByPayingFiveLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := d030CastFaceDown(t, g, "Zombie Cutthroat", "Creature — Zombie", d030Cutthroat)
	life := me.Life
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	if me.Life != life-5 {
		t.Errorf("life %d, want %d", me.Life, life-5)
	}
	if c := effectstest.FindCardAnywhere(t, g, id); c.FaceDownIsPermanent() {
		t.Error("still face down")
	}
}

func TestS82OldD030ZombieCutthroatCannotTurnUpWithoutFiveLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := d030CastFaceDown(t, g, "Zombie Cutthroat", "Creature — Zombie", d030Cutthroat)
	me.Life = 4
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err == nil {
		t.Fatal("turned face up at 4 life")
	}
	if me.Life != 4 {
		t.Errorf("life %d, want 4: nothing was paid", me.Life)
	}
	if c := effectstest.FindCardAnywhere(t, g, id); !c.FaceDownIsPermanent() {
		t.Error("turned face up")
	}
}

func TestS82OldD030WoodcloakerGivesATargetCreatureTrampleWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	id := d030CastFaceDown(t, g, "Woodcloaker", "Creature — Elf", d030Woodcloaker)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("G", "G", "C", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the turned-face-up trigger")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("the target has no trample")
	}
}

func TestS82OldD030TitanicBulvoxHasTrample(t *testing.T) {
	g, me, _ := d030Main(t)
	id := effectstest.B12Push(g, me.ID, "Titanic Bulvox", "Creature — Beast", d030Bulvox, 7, 4)
	if !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Error("no trample")
	}
}

func TestS82OldD030TreetopScoutCanOnlyBeBlockedByFlyers(t *testing.T) {
	g, me, opp := d030Main(t)
	scout := effectstest.B12Push(g, me.ID, "Treetop Scout", "Creature — Elf Scout", d030TreetopScout, 1, 1)
	ground := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(scout, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(ground, scout); err == nil {
		t.Error("a creature without flying blocked the Scout")
	}
	if err := g.DeclareBlocker(flyer, scout); err != nil {
		t.Errorf("a creature with flying could not block the Scout: %v", err)
	}
}

func TestS82OldD030UncontrolledInfestationDestroysTheLandWhenItBecomesTapped(t *testing.T) {
	g, me, _ := d030Main(t)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Nonbasic Land", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	effectstest.CastCatalogSpell(t, g, "Uncontrolled Infestation", "Enchantment — Aura", d030Infestation, effectstest.CardRefs(land))
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(land) {
		t.Fatal("the land was destroyed before it tapped")
	}
	if err := g.TapTargetForEffect(land); err != nil {
		t.Fatalf("tap: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the enchanted land is still on the battlefield after it became tapped")
	}
}

func TestS82OldD030UncontrolledInfestationCannotEnchantABasicLand(t *testing.T) {
	g, me, _ := d030Main(t)
	land := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Uncontrolled Infestation", "Enchantment — Aura", d030Infestation, effectstest.CardRefs(land)); err == nil {
		t.Error("enchanted a basic land")
	}
}

func TestS82OldD030SoulCollectorReturnsACreatureItDamagedWhenItDies(t *testing.T) {
	g, me, opp := d030Main(t)
	collector := effectstest.B12Push(g, me.ID, "Soul Collector", "Creature — Vampire", d030SoulCollector, 3, 4)
	victim := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Victim", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(collector, victim, 2) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCardByID(g, victim)
	if !ok {
		t.Fatalf("the creature did not come back (graveyard %d)", len(opp.Graveyard.Cards))
	}
	if c.Controller != me.ID {
		t.Errorf("returned under %s, want its damager's controller %s", c.Controller, me.ID)
	}
}

func TestS82OldD030SoulCollectorIgnoresACreatureItDidNotDamage(t *testing.T) {
	g, me, opp := d030Main(t)
	effectstest.B12Push(g, me.ID, "Soul Collector", "Creature — Vampire", d030SoulCollector, 3, 4)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), victim, 2) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("a creature the Collector never damaged returned")
	}
}

func TestS82OldD030ThundercloudElementalTapsSmallCreaturesAndGroundsTheRest(t *testing.T) {
	g, me, opp := d030Main(t)
	cloud := effectstest.B12Push(g, me.ID, "Thundercloud Elemental", "Creature — Elemental", d030Thundercloud, 3, 4)
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 1, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 3, 3)
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 3, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 3)
	effectstest.Pr7Activate(t, g, me.ID, cloud, 0, game.ActivateAbilityParams{})
	if !effectstest.PermanentTapped(g, small) {
		t.Error("the toughness-2 creature is untapped")
	}
	if effectstest.PermanentTapped(g, big) || effectstest.PermanentTapped(g, cloud) {
		t.Error("a creature with toughness above 2 was tapped")
	}
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 3)
	effectstest.Pr7Activate(t, g, me.ID, cloud, 1, game.ActivateAbilityParams{})
	if effectstest.HasEffectiveKeyword(t, g, flyer, "flying") {
		t.Error("another creature kept flying")
	}
	if !effectstest.HasEffectiveKeyword(t, g, cloud, "flying") {
		t.Error("the Elemental lost its own flying")
	}
}

func TestS82OldD030TrapDigger(t *testing.T) {
	g, me, opp := d030Main(t)
	digger := effectstest.B12Push(g, me.ID, "Trap Digger", "Creature — Human Soldier", d030TrapDigger, 1, 3)
	land := effectstest.PushLandFor(g, me.ID, "Plains", "Basic Land — Plains")
	other := effectstest.PushLandFor(g, me.ID, "Plains", "Basic Land — Plains")
	attacker := effectstest.B12Push(g, opp.ID, "Ground Attacker", "Creature — Bear", "", 3, 5)
	effectstest.FillPoolColored(me, "W", 1)
	effectstest.FillPool(me, 2)
	effectstest.Pr7Activate(t, g, me.ID, digger, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(land)})
	if c, _ := effectstest.BattlefieldCardByID(g, land); c.Counters["trap"] != 1 {
		t.Fatalf("the land has %d trap counters, want 1", c.Counters["trap"])
	}
	// The second ability needs an attacking creature without flying: opponent's
	// creature attacks on their own turn.
	effectstest.AdvanceToMainOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, me.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, digger, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(attacker), SacrificeIDs: []uuid.UUID{other}}); err == nil {
		t.Error("sacrificed a land with no trap counter")
	}
	effectstest.Pr7Activate(t, g, me.ID, digger, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(attacker), SacrificeIDs: []uuid.UUID{land}})
	if g.Battlefield.Contains(land) {
		t.Error("the trapped land was not sacrificed")
	}
	if got := effectstest.DamageMarkedOn(g, attacker); got != 3 {
		t.Errorf("the attacker took %d, want 3", got)
	}
}
