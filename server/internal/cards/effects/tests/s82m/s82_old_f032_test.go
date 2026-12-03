package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f032_test.go — S82 gap7 batch f032 (#6479). Each test plays the
// real catalog entry.

const (
	f032MothlightOracle   = "46f646ad-1d61-4cd5-b06d-0c0f7d608a5f"
	f032VerdantOracle     = "6fb3d9a8-40f7-439b-82ae-c74e146979ae"
	f032CurriculumOracle  = "2b204c47-1d9e-413d-b963-683918b45d2f"
	f032AlchemistOracle   = "c124bb23-5431-49f0-8217-7863856b3f4e"
	f032InfestationOracle = "deacfee3-ced5-4b85-b680-d1619ac022c8"
	f032PearlOracle       = "a02ac6f9-7551-4f4b-b73e-fc5e9ffd90b0"
	f032SalacinderOracle  = "58a1f533-5559-4897-9cbf-ff6066770330"
	f032CarrierOracle     = "1fa82502-4933-45d2-83b9-93764ded0aae"
	f032ThendarOracle     = "3a928b39-413b-4b4c-9a05-c421b185e5b5"
)

func f032Conjured(z *game.Zone, name string) int {
	n := 0
	if z == nil {
		return 0
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			n++
		}
	}
	return n
}

func f032BattlefieldConjured(g *game.Game, name string) (n, tapped int) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == name {
				n++
				if c.Tapped {
					tapped++
				}
			}
		}
	})
	return
}

func f032Card(g *game.Game, id uuid.UUID) (c game.Card, ok bool) {
	g.ReadSnapshot(func() {
		if p := effectstest.FindBattlefieldCardForTest(g, id); p != nil {
			c, ok = *p, true
		}
	})
	return
}

func f032Tap(g *game.Game, ids ...uuid.UUID) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			for _, id := range ids {
				if g.Battlefield.Cards[i].InstanceID == id {
					g.Battlefield.Cards[i].Tapped = true
				}
			}
		}
	})
}

func TestF032MothlightProcessionistGivesEnchantmentSpellsConvokeAndConjuresItselfOnEerie(t *testing.T) {
	spec, ok := effects.Lookup(f032MothlightOracle)
	if !ok || len(spec.GrantedTapCosts) != 1 {
		t.Fatalf("granted tap costs = %d, want 1", len(spec.GrantedTapCosts))
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	grant := spec.GrantedTapCosts[0]
	if !grant.Spells(g, me.ID, game.Card{Name: "Aura", TypeLine: "Enchantment — Aura"}, game.ZoneHand) {
		t.Error("an enchantment spell does not have convoke")
	}
	if grant.Spells(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear"}, game.ZoneHand) {
		t.Error("a creature spell has convoke")
	}
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Mothlight Processionist", "Creature — Human Cleric", f032MothlightOracle, false)
	effectstest.EnterFromHand(t, g, me.ID, "Test Enchantment", "Enchantment", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := f032Conjured(me.Hand, "Mothlight Processionist"); n != 1 {
		t.Fatalf("%d conjured Processionists in hand after an enchantment entered, want 1", n)
	}
	// A creature entering does not trigger eerie.
	effectstest.EnterFromHand(t, g, me.ID, "Test Bear", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := f032Conjured(me.Hand, "Mothlight Processionist"); n != 1 {
		t.Fatalf("%d conjured Processionists after a creature entered, want still 1", n)
	}
	// At the next end step the conjured card is discarded.
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f032Conjured(me.Hand, "Mothlight Processionist"); n != 0 {
		t.Fatalf("%d conjured Processionists still in hand after the end step, want 0", n)
	}
	if n := f032Conjured(me.Graveyard, "Mothlight Processionist"); n != 1 {
		t.Fatalf("%d in the graveyard, want the discarded one", n)
	}
}

func TestF032VerdantDreadManifestsDreadForItselfAndEachConjuredCopy(t *testing.T) {
	g, me := effectstest.SpeedGame(t)
	effectstest.EnterFromHand(t, g, me.ID, "Verdant Dread", "Enchantment", f032VerdantOracle)
	if n := effectstest.AnswerManifestDread(t, g, me.ID); n != 1 {
		t.Fatalf("%d manifest dread prompts for Verdant Dread entering, want 1", n)
	}
	dread := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Verdant Dread", "Enchantment", f032VerdantOracle, false)
	effectstest.PayMana(t, g, me, "{G}{G}{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, dread, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("conjure ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	copies := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Verdant Dread" {
				copies++
			}
		}
	})
	if copies != 1 {
		t.Fatalf("%d conjured Verdant Dreads on the battlefield, want 1", copies)
	}
	// Three Verdant Dreads are on the battlefield (the first, the pushed one and the
	// conjured copy): each sees the copy enter, so three manifests are owed.
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	if n := effectstest.AnswerManifestDread(t, g, me.ID); n != 3 {
		t.Fatalf("%d manifest dread prompts after conjuring a copy next to two others, want 3 (one per Verdant Dread)", n)
	}
}

func TestF032CurrentCurriculumGivesTheFirstMerfolkSpellConvokeAndConjuresASchoolmaster(t *testing.T) {
	spec, ok := effects.Lookup(f032CurriculumOracle)
	if !ok || len(spec.GrantedTapCosts) != 1 {
		t.Fatalf("granted tap costs = %d, want 1", len(spec.GrantedTapCosts))
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	grant := spec.GrantedTapCosts[0]
	merfolk := game.Card{Name: "Fish", TypeLine: "Creature — Merfolk"}
	if !grant.Spells(g, me.ID, merfolk, game.ZoneHand) {
		t.Error("the first Merfolk spell does not have convoke")
	}
	if grant.Spells(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear"}, game.ZoneHand) {
		t.Error("a non-Merfolk spell has convoke")
	}
	// After a Merfolk spell has been cast this turn, a second one has no convoke.
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastFromHandForTest(t, g, me, "Fish", "Creature — Merfolk", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if grant.Spells(g, me.ID, merfolk, game.ZoneHand) {
		t.Error("the second Merfolk spell this turn has convoke")
	}
}

func TestF032CurrentCurriculumConjuresASchoolmasterAtEndStepWithTwoTappedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Current Curriculum", "Enchantment", f032CurriculumOracle, false)
	a := effectstest.B12Push(g, me.ID, "Bear A", "Creature — Bear", "", 2, 2)
	b := effectstest.B12Push(g, me.ID, "Bear B", "Creature — Bear", "", 2, 2)
	f032Tap(g, a)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := f032BattlefieldConjured(g, "Stonybrook Schoolmaster"); n != 0 {
		t.Fatalf("%d Schoolmasters with one tapped creature, want 0", n)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.PushCatalogPermanentWithID(g2, uuid.New(), me2.ID, "Current Curriculum", "Enchantment", f032CurriculumOracle, false)
	a2 := effectstest.B12Push(g2, me2.ID, "Bear A", "Creature — Bear", "", 2, 2)
	b2 := effectstest.B12Push(g2, me2.ID, "Bear B", "Creature — Bear", "", 2, 2)
	f032Tap(g2, a2, b2)
	_ = b
	effectstest.AdvanceToEndStep(t, g2)
	effectstest.PassPriorityAroundTable(t, g2)
	if n, tapped := f032BattlefieldConjured(g2, "Stonybrook Schoolmaster"); n != 1 || tapped != 1 {
		t.Fatalf("%d Schoolmasters (%d tapped) with two tapped creatures, want one, tapped", n, tapped)
	}
}

func TestF032GiltLeafAlchemistConjuresAForestOnlyWithTwoElvesInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	alch := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Gilt-Leaf Alchemist", "Creature — Elf Druid", f032AlchemistOracle, false)
	effectstest.GraveyardCardOf(g, me, "Elf One", "Creature — Elf", "{G}", "")
	if err := g.ActivateCatalogAbility(me.ID, alch, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with one Elf in the graveyard")
	}
	effectstest.GraveyardCardOf(g, me, "Elf Two", "Creature — Elf Warrior", "{G}", "")
	if err := g.ActivateCatalogAbility(me.ID, alch, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with two Elves: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n, tapped := f032BattlefieldConjured(g, "Forest"); n != 1 || tapped != 0 {
		t.Fatalf("%d conjured Forests (%d tapped), want one, untapped", n, tapped)
	}
}

func TestF032InfestationConjuresABlowflyAndPutsAMinusOneCounterOnEachCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.B12Push(g, me.ID, "My Bear", "Creature — Bear", "", 3, 3)
	theirs := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 3, 3)
	inf := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: inf, Name: "Infestation", TypeLine: "Creature — Elemental Incarnation", OracleID: f032InfestationOracle,
		Power: 6, Toughness: 5, Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, inf); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := f032BattlefieldConjured(g, "Blowfly Infestation"); n != 1 {
		t.Fatalf("%d conjured Blowfly Infestations, want 1", n)
	}
	for _, id := range []uuid.UUID{mine, theirs, inf} {
		c, ok := f032Card(g, id)
		if !ok || c.Counters[game.CounterMinusOne] != 1 {
			t.Errorf("%v: -1/-1 counters %v, want 1", id, c.Counters)
		}
	}
}

func TestF032InfestationEvokePaysThreeLifeAndSacrificesItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	life := me.Life
	card := game.Card{Name: "Infestation", TypeLine: "Creature — Elemental Incarnation", ManaCost: "{3}{B}{B}", OracleID: f032InfestationOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(card)
	effectstest.PayMana(t, g, me, "{B}{B}{C}")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{AlternativeCost: "evoke", Strict: true}); err != nil {
		t.Fatalf("evoke: %v", err)
	}
	if me.Life != life-3 {
		t.Fatalf("life %d -> %d, want 3 paid", life, me.Life)
	}
	// Two triggers (the enters trigger and evoke's sacrifice): order them, then settle.
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	for i := 0; i < 6; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if effectstest.ZoneOf(g, card.InstanceID) != game.ZoneGraveyard {
		t.Fatalf("the evoked Infestation is in %q, want the graveyard", effectstest.ZoneOf(g, card.InstanceID))
	}
}

func TestF032PreponderantPearlConjuresPonderThenSacrificesForFloodedStrandOnMerfolkDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pearl := effectstest.EnterFromHand(t, g, me.ID, "Preponderant Pearl", "Kindred Artifact — Merfolk", f032PearlOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f032Conjured(me.Hand, "Ponder"); n != 1 {
		t.Fatalf("%d conjured Ponders in hand, want 1", n)
	}
	fish := effectstest.B12Push(g, me.ID, "Fish", "Creature — Merfolk", "", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, fish)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, pearl) != game.ZoneGraveyard {
		t.Fatalf("the Pearl is in %q, want the graveyard", effectstest.ZoneOf(g, pearl))
	}
	if n := f032Conjured(me.Hand, "Flooded Strand"); n != 1 {
		t.Fatalf("%d conjured Flooded Strands in hand, want 1", n)
	}
}

func TestF032SalacinderAndSootConjuresByModeOnEnteringAndOnElementalSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Salacinder and Soot, Rascals", "Legendary Creature — Elemental", f032SalacinderOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
	if pick == nil {
		t.Fatalf("no mode prompt on entering: %+v", g.PendingChoices)
	}
	if err := g.ResolveModePick(pick.ID, me.ID, []int{0}); err != nil {
		t.Fatalf("pick the first mode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := f032Conjured(me.Hand, "Rite of Flame"); n != 1 {
		t.Fatalf("%d conjured Rite of Flame, want 1", n)
	}
	// An Elemental spell triggers it again; another creature spell does not.
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastFromHandForTest(t, g, me, "Bear", "Creature — Bear", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID); p != nil {
		t.Fatal("a Bear spell triggered Salacinder and Soot")
	}
	effectstest.CastFromHandForTest(t, g, me, "Spark", "Creature — Elemental", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	pick = effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
	if pick == nil {
		t.Fatal("an Elemental spell did not trigger Salacinder and Soot")
	}
	if err := g.ResolveModePick(pick.ID, me.ID, []int{1}); err != nil {
		t.Fatalf("pick the second mode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := f032Conjured(me.Hand, "Take Inventory"); n != 1 {
		t.Fatalf("%d conjured Take Inventory, want 1", n)
	}
}

func TestF032SquadronCarrierGrantsExhaustToEverySpacecraftOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	carrier := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Squadron Carrier", "Artifact — Spacecraft", f032CarrierOracle, false)
	other := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Test Spacecraft", "Artifact — Spacecraft", "", false)
	row := effectstest.ActivatedRowOf(t, g, me.ID, other, 0)
	if row.Label == "" {
		t.Fatal("a Spacecraft did not get the granted exhaust ability")
	}
	effectstest.PayMana(t, g, me, "{W}")
	if err := g.ActivateCatalogAbility(me.ID, carrier, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("exhaust on the Carrier itself: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := f032BattlefieldConjured(g, "Starfighter Pilot"); n != 1 {
		t.Fatalf("%d conjured Starfighter Pilots, want 1", n)
	}
	effectstest.PayMana(t, g, me, "{W}")
	if err := g.ActivateCatalogAbility(me.ID, carrier, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the Carrier's exhaust ability was activated twice")
	}
}

func TestF032ThendarConjuresWastesForTheLandsControllerAndDestroysANonbasicLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Thendar, the Overminer", "Legendary Creature — Kavu Pirate", f032ThendarOracle, false)
	nonbasic := effectstest.PushCatalogPermanentWithID(g, uuid.New(), opp.ID, "Odd Land", "Land", "", false)
	basic := effectstest.PushCatalogPermanentWithID(g, uuid.New(), opp.ID, "Plains", "Basic Land — Plains", "", false)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(basic) })
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := f032BattlefieldConjured(g, "Wastes"); n != 0 {
		t.Fatalf("a basic land dying conjured %d Wastes", n)
	}
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(nonbasic) })
	effectstest.PassPriorityAroundTable(t, g)
	n, tapped := 0, 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == "Wastes" && c.Controller == opp.ID && c.Owner == opp.ID {
				n++
				if c.Tapped {
					tapped++
				}
			}
		}
	})
	if n != 1 || tapped != 1 {
		t.Fatalf("%d Wastes under the land's controller (%d tapped), want one, tapped", n, tapped)
	}
}

func TestF032ThendarDestroysANonbasicLandAtEndStepWithTwoTappedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Thendar, the Overminer", "Legendary Creature — Kavu Pirate", f032ThendarOracle, false)
	a := effectstest.B12Push(g, me.ID, "Bear A", "Creature — Bear", "", 2, 2)
	b := effectstest.B12Push(g, me.ID, "Bear B", "Creature — Bear", "", 2, 2)
	f032Tap(g, a, b)
	land := effectstest.PushCatalogPermanentWithID(g, uuid.New(), opp.ID, "Odd Land", "Land", "", false)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AnswerPickTarget(t, g, land)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, land) == game.ZoneBattlefield {
		t.Fatalf("the nonbasic land is still on the battlefield")
	}
}

func TestF032SquadronCarrierGivesCreaturesFlyingOnlyAtTenChargeCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	carrier := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Squadron Carrier", "Artifact — Spacecraft", f032CarrierOracle, false)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	if effectstest.P1g2HasKeyword(g, bear, "flying") {
		t.Fatal("a creature has flying with no charge counters")
	}
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(carrier, game.CounterCharge, 10) })
	g.RunStateChecksForTest()
	if !effectstest.P1g2HasKeyword(g, bear, "flying") {
		t.Fatal("a creature has no flying with ten charge counters")
	}
	c, ok := f032Card(g, carrier)
	if !ok || !c.IsCreature() || c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Fatalf("the Carrier at ten counters: creature %v %d/%d, want a 4/4 creature", c.IsCreature(), c.CurrentPower(), c.CurrentToughness())
	}
}
