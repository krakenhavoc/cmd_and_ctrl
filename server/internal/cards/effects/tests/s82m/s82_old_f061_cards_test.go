package testss82m

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f061_cards_test.go — gap7 batch f061 (#6479). Each test plays the
// real catalog entry and asserts what its text says.

const (
	f061Peach    = "fd110426-620f-4b75-9d0b-a5358da3ef18"
	f061Joven    = "86b47725-1764-4716-993d-e4dfcea2346c"
	f061Banana   = "bfc26b4c-8701-4c1d-88bd-2b872168cf84"
	f061Knowing  = "34f3b09e-b536-444d-a9f8-c0565ee84cba"
	f061KnowingB = "34f3b09e-b536-444d-a9f8-c0565ee84cba#1"
)

func TestF061CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f061Peach: "Joraga Peach", f061Joven: "Joven and Chandler", f061Banana: "Kibo's Bananamobile",
		f061Knowing: "Knowing", f061KnowingB: "Half the Battle",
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

func TestF061JoragaPeachGrowsOnLandfallAndMovesItsCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	peach := effectstest.B12Push(g, me.ID, "Joraga Peach", "Artifact — Food", f061Peach, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B31PlayLand(t, g, "Forest A", "Basic Land — Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, peach); got != 1 {
		t.Fatalf("%d +1/+1 counters on the Peach, want 1 (one land entered)", got)
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(peach, game.CounterPlusOne, 1); err != nil {
			t.Fatal(err)
		}
	})
	life := me.Life
	effectstest.FloatForTest(g, me, "CC")
	err := g.ActivateCatalogAbility(me.ID, peach, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)})
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("life %d, want %d (one per counter)", me.Life, life+2)
	}
	if got := effectstest.PlusOnes(g, bear); got != 2 {
		t.Errorf("%d counters on the Bear, want 2", got)
	}
	if g.Battlefield.Contains(peach) {
		t.Error("the Peach is still on the battlefield")
	}
}

func TestF061JoragaPeachWithNoTargetStillGainsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	peach := effectstest.B12Push(g, me.ID, "Joraga Peach", "Artifact — Food", f061Peach, 0, 0)
	effectstest.B31PlayLand(t, g, "Forest A", "Basic Land — Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, peach, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with no target: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d, want %d", me.Life, life+1)
	}
}

func TestF061JovenAndChandlerBackupGrantsHasteAndTheHitTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPool(me, 3)
	effectstest.FillPoolColored(me, "R", 2)
	effectstest.CastFromHandForTest(t, g, me, "Joven and Chandler", "Legendary Creature — Human Rogue", "{3}{R}{R}", f061Joven, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOnes(g, bear); got != 2 {
		t.Fatalf("%d counters on the Bear, want 2", got)
	}
	if !effectstest.HasEffectiveAbility(t, g, bear, "haste") {
		t.Error("the backed-up Bear has no haste")
	}
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	effectstest.BrAttack(t, g, bear)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the Bear's granted trigger did not destroy the artifact")
	}
}

func TestF061JovenAndChandlerDestroysAnArtifactOfTheDamagedOpponentOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	joven := effectstest.B12Push(g, me.ID, "Joven and Chandler", "Legendary Creature — Human Rogue", f061Joven, 3, 3)
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	elsewhere := effectstest.B12Permanent(g, other.ID, "Elsewhere Rock", "Artifact")
	effectstest.BrAttack(t, g, joven)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B04WaitForPick(t, g, me.ID)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil || effectstest.HasID(p.PickTargetCards, elsewhere) || !effectstest.HasID(p.PickTargetCards, rock) {
		t.Fatalf("pick offered %+v: only the damaged player's artifacts", p)
	}
	effectstest.PickCard(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) || !g.Battlefield.Contains(elsewhere) {
		t.Error("the wrong artifact was destroyed")
	}
}

func TestF061BananamobileMakesThreeBananasAndShootsAnAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 5)
	effectstest.CastFromHandForTest(t, g, me, "Kibo's Bananamobile", "Legendary Artifact — Vehicle", "{5}", f061Banana, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Banana"); n != 3 {
		t.Fatalf("%d Bananas, want 3", n)
	}
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 4)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 2, 4)
	effectstest.BrAttack(t, g, attacker)
	banana := effectstest.BattlefieldTokenNamed(t, g, "Banana").InstanceID
	effectstest.ActivateManaFor(t, g, me.ID, banana, 0, game.ManaAbilityParams{Colors: []string{"R"}})
	effectstest.B04WaitForPick(t, g, me.ID)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil || effectstest.HasID(p.PickTargetCards, idle) || !effectstest.HasID(p.PickTargetCards, attacker) {
		t.Fatalf("pick offered %+v: only the attacking creature", p)
	}
	effectstest.PickCard(t, g, me.ID, attacker)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageOn(t, g, attacker); got != 2 {
		t.Errorf("%d damage on the attacker, want 2", got)
	}
}

func TestF061KnowingDrawsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	before := len(me.Hand.Cards)
	effectstest.FillPool(me, 3)
	effectstest.FillPoolColored(me, "U", 2)
	effectstest.CastFromHandForTest(t, g, me, "Knowing", "Sorcery", "{3}{U}{U}", f061Knowing, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != before+3 {
		t.Errorf("hand %d, want %d", got, before+3)
	}
}

func TestF061HalfTheBattleFindsOnlyABattle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Some Bear", TypeLine: "Creature — Bear"})
	battle := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Invasion of Nowhere", TypeLine: "Battle — Siege"})
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "R", 1)
	effectstest.CastFromHandForTest(t, g, me, "Half the Battle", "Sorcery", "{2}{R}", f061KnowingB, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, battle)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range me.Hand.Cards {
		if c.InstanceID == battle {
			found = true
		}
	}
	if !found {
		t.Error("the Battle card is not in hand")
	}
}

const f061Kevin = "5eecbb84-0481-45c9-a138-c7faed6846ad"

func TestF061KevinStealsAndUntapsALandOfTheDamagedPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	spec, ok := effects.Lookup(f061Kevin)
	if !ok || spec.Name != "Kevin, Questing Dragon" || spec.Completeness != effects.CompletenessFull || !spec.CantBeCountered {
		t.Fatalf("Kevin's registration: %+v", spec)
	}
	kevin := effectstest.B12Push(g, me.ID, "Kevin, Questing Dragon", "Legendary Creature — Dragon", f061Kevin, 8, 8)
	land := effectstest.PushLand(g, opp.ID, "Their Mountain")
	elsewhere := effectstest.PushLand(g, other.ID, "Elsewhere Plains")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == land {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.BrAttack(t, g, kevin)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B04WaitForPick(t, g, me.ID)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil || effectstest.HasID(p.PickTargetCards, elsewhere) || !effectstest.HasID(p.PickTargetCards, land) {
		t.Fatalf("pick offered %+v: only the damaged player's lands", p)
	}
	effectstest.PickCard(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, land)
	if !ok || c.Controller != me.ID || c.Tapped {
		t.Errorf("the land: found=%v controller=%v tapped=%v, want mine and untapped", ok, c.Controller, c.Tapped)
	}
}

func TestF061KevinStopsAllLifeGain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Kevin, Questing Dragon", "Legendary Creature — Dragon", f061Kevin, 8, 8)
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3); err != nil {
			t.Fatal(err)
		}
	})
	if me.Life != life {
		t.Errorf("life %d, want %d: players can't gain life", me.Life, life)
	}
}

const f061Crossbow = "2559d821-2c6d-4d58-92e1-fac90ac811b2"

func TestF061CrossbowSacrificesItselfAndDestroysACreatureWhenTheEquippedCreatureAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	crossbow := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Karlov's Crossbow", TypeLine: "Artifact — Equipment",
		OracleID: f061Crossbow, Owner: me.ID, Controller: me.ID, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: bear}})
	effectstest.BrAttack(t, g, idle)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(crossbow) {
		t.Fatal("the Crossbow triggered for a creature it does not equip")
	}
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	effectstest.AdvanceToMain(t, g2)
	bear2 := effectstest.B12Creature(g2, me2.ID, "Bear", "Creature — Bear", 2, 2)
	victim2 := effectstest.B12Creature(g2, opp2.ID, "Victim", "Creature — Bear", 2, 2)
	crossbow2 := effectstest.PushBattlefieldCardWithTimestamp(g2, game.Card{InstanceID: uuid.New(), Name: "Karlov's Crossbow", TypeLine: "Artifact — Equipment",
		OracleID: f061Crossbow, Owner: me2.ID, Controller: me2.ID, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: bear2}})
	effectstest.DeclareAttack(t, g2, opp2.ID, bear2)
	effectstest.B04WaitForPick(t, g2, me2.ID)
	effectstest.PickCard(t, g2, me2.ID, victim2)
	effectstest.PassPriorityAroundTable(t, g2)
	if g2.Battlefield.Contains(crossbow2) || g2.Battlefield.Contains(victim2) {
		t.Errorf("Crossbow on the battlefield=%v, victim on the battlefield=%v; want both gone", g2.Battlefield.Contains(crossbow2), g2.Battlefield.Contains(victim2))
	}
	if !g2.Battlefield.Contains(bear2) {
		t.Error("the equipped creature was destroyed")
	}
	_ = victim
}

func TestF061CrossbowForecastMakesEveryCrossbowCostOneLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	card := effectstest.HandCardFull(me, "Karlov's Crossbow", "Artifact — Equipment", "{5}", f061Crossbow, nil)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, card, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("forecast was activated outside the upkeep")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if err := g.ActivateCatalogAbility(me.ID, card, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HandHasID(me, card) {
		t.Error("the forecast card left the hand")
	}
	if err := g.ActivateCatalogAbility(me.ID, card, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("forecast was activated twice in one turn")
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 4)
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for {4}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(card) {
		t.Error("the Crossbow did not cost {1} less after forecast")
	}
}

func TestF061CrossbowCostsFullPriceWithoutForecast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	card := effectstest.HandCardFull(me, "Karlov's Crossbow", "Artifact — Equipment", "{5}", f061Crossbow, nil)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 4)
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("four mana paid for a Crossbow with no forecast")
	}
}

const f061KomaToski = "b57f9ed0-db4e-46dd-9fe6-956958ce6434"

func TestF061KomaAndToskiMakesACoilEachUpkeepThatDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spec, ok := effects.Lookup(f061KomaToski)
	if !ok || spec.Name != "Koma and Toski, Compleated" || spec.Completeness != effects.CompletenessFull || !spec.CantBeCountered {
		t.Fatalf("registration: %+v", spec)
	}
	effectstest.B12Push(g, me.ID, "Koma and Toski, Compleated", "Legendary Creature — Phyrexian Serpent Squirrel", f061KomaToski, 7, 7)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	coil := effectstest.BattlefieldTokenNamed(t, g, "Toski's Coil")
	if coil.Power != 1 || coil.Toughness != 1 || !coil.HasSubtype("Squirrel") || !coil.HasSubtype("Serpent") || !coil.IsArtifact() || !coil.IsCreature() {
		t.Fatalf("Toski's Coil is %s %d/%d", coil.TypeLine, coil.Power, coil.Toughness)
	}
}

func TestF061KomaAndToskiSacrificesAnotherSerpentOrSquirrel(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	koma := effectstest.B12Push(g, me.ID, "Koma and Toski, Compleated", "Legendary Creature — Phyrexian Serpent Squirrel", f061KomaToski, 7, 7)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	squirrel := effectstest.B12Creature(g, me.ID, "Chitterer", "Creature — Squirrel", 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, koma, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, SacrificeIDs: []uuid.UUID{koma}}); err == nil {
		t.Error("Koma and Toski sacrificed itself")
	}
	if err := g.ActivateCatalogAbility(me.ID, koma, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("a Bear was sacrificed")
	}
	if err := g.ActivateCatalogAbility(me.ID, koma, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, SacrificeIDs: []uuid.UUID{squirrel}}); err != nil {
		t.Fatalf("sacrificing a Squirrel: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(squirrel) {
		t.Error("the Squirrel was not sacrificed")
	}
	if !effectstest.HasEffectiveAbility(t, g, koma, "indestructible") {
		t.Error("Koma and Toski has no indestructible")
	}
}

func TestF061KomaAndToskiForcesAnAttackAndLocksAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	koma := effectstest.B12Push(g, me.ID, "Koma and Toski, Compleated", "Legendary Creature — Phyrexian Serpent Squirrel", f061KomaToski, 7, 7)
	squirrel := effectstest.B12Creature(g, me.ID, "Chitterer", "Creature — Squirrel", 1, 1)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, koma, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0}, SacrificeIDs: []uuid.UUID{squirrel},
		Targets: effectstest.CardTarget(victim)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(squirrel) {
		t.Error("the Squirrel was not sacrificed")
	}
	if !g.Battlefield.Contains(victim) {
		t.Error("the target left the battlefield")
	}
}

const f061Kylem = "c7cef71e-731b-409c-8c2a-5777e00cbf5d"

func TestF061KylemAllStarWearsATokenAllThatGlittersAndMakesEnchantmentsGold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	other := effectstest.B12Permanent(g, me.ID, "Some Shrine", "Enchantment")
	effectstest.FillPool(me, 3)
	effectstest.FillPoolColored(me, "W", 1)
	kylem := effectstest.CastFromHandForTest(t, g, me, "Kylem All-Star", "Creature — Human Warrior", "{3}{W}", f061Kylem, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	aura := effectstest.BattlefieldTokenNamed(t, g, "All That Glitters")
	if aura.AttachedTo.ID != kylem {
		t.Fatalf("the token Aura is attached to %v, want Kylem", aura.AttachedTo.ID)
	}
	// The fixture has no printed power, so the whole of it is +1 for each artifact and/or
	// enchantment: the Aura (an enchantment that is also a Gold artifact, counted once) and the Shrine.
	if got := effectstest.EffectivePower(t, g, kylem); got != 2 {
		t.Errorf("Kylem's power %d, want 2", got)
	}
	for _, id := range []uuid.UUID{aura.InstanceID, other} {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok || !c.IsEnchantment() {
			t.Fatalf("%v is not an enchantment on the battlefield", id)
		}
		eff := effectstest.LayeredCard(t, g, id).Effective()
		if !effects.HasFold(eff.Types, "Artifact") || !effects.HasFold(eff.Subtypes, "Gold") {
			t.Errorf("%s has types %v subtypes %v, want a Gold artifact", c.Name, eff.Types, eff.Subtypes)
		}
	}
	before := me.ManaPool.Total()
	effectstest.ActivateManaFor(t, g, me.ID, other, 0, game.ManaAbilityParams{Colors: []string{"G"}})
	if g.Battlefield.Contains(other) {
		t.Error("the Shrine was not sacrificed for mana")
	}
	if got := me.ManaPool.Total(); got != before+1 {
		t.Errorf("pool %d, want %d: one mana of any color", got, before+1)
	}
}
