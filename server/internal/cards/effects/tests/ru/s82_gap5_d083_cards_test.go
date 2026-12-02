package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d083_cards_test.go — Time Spiral and Planar Chaos cards of gap batch
// d083 (#5595, S82). Every test plays the real catalog entry through the engine.

const (
	d083FuryCharm   = "b86b1878-65a9-48df-9727-1e80683d7e86"
	d083Avenger     = "c1b4a6cf-ac9c-410f-9982-31e371d49aed"
	d083Lavacore    = "70b6fde2-f759-4478-926c-b5601b7d903b"
	d083LifeLimb    = "d0d7250b-70d2-43f9-ae15-837227061ccb"
	d083Magus       = "8ab4d31e-7187-4ba1-97cb-1a0a11ab28bf"
	d083Mantle      = "65c0d59b-3a94-49af-94cd-2ab4820a51f3"
	d083Mirri       = "19d6a20b-4641-4c79-ae70-ed1ad5085472"
	d083Firebird    = "e91ed165-b86f-45e8-95b4-bce79da4ab5a"
	d083Mycologist  = "af0bf083-0624-4ccd-b282-a35937e925fe"
	d083Mycoderm    = "e76a1371-76c8-46dd-ba43-87fb0ab940d4"
	d083RiftBolt    = "2b8afa9f-4236-4c02-a8d5-3c145caecfd6" // a suspend card, for Fury Charm's third bullet
	d083WaningWurm  = "4921a314-fce7-4f3c-8546-6cf520a2c104" // vanishing 2
	d083Insect      = "Insect"
	d083Saproling   = "Saproling"
	d083PlainsLabel = "Plains"
)

func TestD083EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d083FuryCharm:  "Fury Charm",
		d083Avenger:    "Jodah's Avenger",
		d083Lavacore:   "Lavacore Elemental",
		d083LifeLimb:   "Life and Limb",
		d083Magus:      "Magus of the Tabernacle",
		d083Mantle:     "Mantle of Leadership",
		d083Mirri:      "Mirri the Cursed",
		d083Firebird:   "Molten Firebird",
		d083Mycologist: "Mycologist",
		d083Mycoderm:   "Pallid Mycoderm",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d083TimeCounters(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				n = c.Counters[game.CounterTime]
			}
		}
	})
	return n
}

func d083CastModal(t *testing.T, g *game.Game, mode int, targets []game.TargetRef) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Fury Charm", TypeLine: "Instant", OracleID: d083FuryCharm, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Modes: []int{mode}, Targets: targets}); err != nil {
		t.Fatalf("cast Fury Charm mode %d: %v", mode, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD083FuryCharmDestroysAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	d083CastModal(t, g, 0, effectstest.CardTarget(rock))
	if g.Battlefield.Contains(rock) || !g.Battlefield.Contains(bear) {
		t.Error("Fury Charm did not destroy exactly the artifact")
	}
}

func TestD083FuryCharmPumpsAndGivesTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	d083CastModal(t, g, 1, effectstest.CardTarget(bear))
	if p, th := effectstest.PtOf(t, g, bear); p != 3 || th != 3 {
		t.Errorf("the creature is %d/%d, want 3/3", p, th)
	}
	if !effectstest.HasKeywordOf(g, bear, "trample") {
		t.Error("the creature did not gain trample")
	}
}

func TestD083FuryCharmRemovesTwoTimeCountersFromAPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	wurm := effectstest.B38CastCreature(t, g, "Waning Wurm", "Creature — Zombie Wurm", d083WaningWurm, 7, 6)
	if got := d083TimeCounters(g, wurm); got != 2 {
		t.Fatalf("%d time counters on the Wurm, want 2", got)
	}
	d083CastModal(t, g, 2, effectstest.CardTarget(wurm))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wurm) {
		t.Error("both time counters came off, so vanishing should have sacrificed the Wurm")
	}
}

func TestD083FuryCharmRemovesTwoTimeCountersFromASuspendedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: id, Name: "Rift Bolt", TypeLine: "Sorcery", ManaCost: "{2}{R}", OracleID: d083RiftBolt, Owner: me.ID, Controller: me.ID})
	effectstest.PutCounters(t, g, id, game.CounterTime, 3)
	// A card in exile with no suspend is not a legal target.
	plain := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: plain, Name: "Plain Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.PutCounters(t, g, plain, game.CounterTime, 3)
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Fury Charm", TypeLine: "Instant", OracleID: d083FuryCharm, Owner: me.ID, Controller: me.ID})
	charm := me.Hand.Cards[len(me.Hand.Cards)-1].InstanceID
	if err := g.CastSpell(me.ID, charm, game.CastSpellParams{Strict: true, Modes: []int{2}, Targets: effectstest.CardTarget(plain)}); err == nil {
		t.Fatal("a non-suspended exiled card was accepted")
	}
	if err := g.CastSpell(me.ID, charm, game.CastSpellParams{Modes: []int{2}, Targets: effectstest.CardTarget(id)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 1 {
		t.Errorf("%d time counters left on the suspended card, want 1", got)
	}
}

func TestD083JodahsAvengerShrinksAndGainsTheChosenKeyword(t *testing.T) {
	for i, kw := range []string{"double strike", "protection from red", "vigilance", "shadow"} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		avenger := effectstest.B12Push(g, me.ID, "Jodah's Avenger", "Creature — Shapeshifter", d083Avenger, 4, 4)
		effectstest.AdvanceToMain(t, g)
		if err := g.ActivateCatalogAbility(me.ID, avenger, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("%s: activate: %v", kw, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerOptionPick(t, g, me.ID, i)
		if p, th := effectstest.PtOf(t, g, avenger); p != 3 || th != 3 {
			t.Errorf("%s: it is %d/%d, want 3/3", kw, p, th)
		}
		if !effectstest.HasKeywordOf(g, avenger, kw) {
			t.Errorf("%s: it did not gain %s", kw, kw)
		}
		for _, other := range []string{"double strike", "vigilance", "shadow"} {
			if other != kw && effectstest.HasKeywordOf(g, avenger, other) {
				t.Errorf("%s: it also has %s", kw, other)
			}
		}
	}
}

func TestD083LavacoreElementalGrowsItsTimerWhenYourCreatureConnects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lava := effectstest.B38CastCreature(t, g, "Lavacore Elemental", "Creature — Elemental", d083Lavacore, 5, 3)
	if got := d083TimeCounters(g, lava); got != 1 {
		t.Fatalf("%d time counters on entering, want 1 (vanishing 1)", got)
	}
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	opponentsBear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	_ = opponentsBear
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if got := d083TimeCounters(g, lava); got != 2 {
		t.Errorf("%d time counters after my creature hit a player, want 2", got)
	}
}

func TestD083LavacoreElementalVanishesAtTheNextUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	lava := effectstest.B38CastCreature(t, g, "Lavacore Elemental", "Creature — Elemental", d083Lavacore, 5, 3)
	effectstest.Cmdr2B17NextUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(lava) {
		t.Error("the Elemental survived the removal of its only time counter")
	}
}

func TestD083LifeAndLimbMakesForestsAndSaprolingsGreenOneOneForestCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Life and Limb", "Enchantment", d083LifeLimb, false)
	forest := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	plains := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
	token := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Saproling", TypeLine: "Token Creature — Saproling", Power: 3, Toughness: 3, Colors: []string{"G"}})
	for name, id := range map[string]uuid.UUID{"Forest": forest, "Saproling": token} {
		c := effectstest.LayeredCard(t, g, id)
		if !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Saproling") || !c.HasSubtype("Forest") {
			t.Errorf("%s is not a Saproling Forest creature land: %q", name, c.TypeLine)
		}
		if p, th := effectstest.PtOf(t, g, id); p != 1 || th != 1 {
			t.Errorf("%s is %d/%d, want 1/1", name, p, th)
		}
		if !c.HasColor("G") {
			t.Errorf("%s is not green", name)
		}
	}
	if c := effectstest.LayeredCard(t, g, plains); c.IsCreature() {
		t.Error("a Plains became a creature")
	}
}

func TestD083MagusOfTheTabernacleTaxesEveryCreature(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, me.ID, "Magus of the Tabernacle", "Creature — Human Wizard", d083Magus, 2, 6)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.FloatMana(t, g, opp, "{G}")
		}
		effectstest.AnswerPayUnless(t, g, opp.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(theirs); got != pay {
			t.Errorf("paid %v: their creature on the battlefield = %v", pay, got)
		}
		if !opp.Graveyard.Contains(theirs) && !pay {
			t.Error("the creature was not sacrificed to the graveyard")
		}
	}
}

func TestD083MantleOfLeadershipPumpsTheEnchantedCreatureWhenAnyCreatureEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AssertKeywords(t, g, effectstest.B12Push(g, me.ID, "Mantle of Leadership", "Enchantment — Aura", d083Mantle, 0, 0), "flash")
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 2, 2)
	aura := effectstest.PushCatalogPermanent(g, me.ID, "Mantle of Leadership", "Enchantment — Aura", d083Mantle, false)
	g.WithWriteLock(func() { _ = g.AttachForEffect(aura, game.TargetRef{Kind: game.TargetCard, ID: host}) })
	effectstest.B38CastCreature(t, g, "Newcomer", "Creature — Bear", "", 1, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, host); p != 4 || th != 4 {
		t.Errorf("the enchanted creature is %d/%d after a creature entered, want 4/4", p, th)
	}
}

func TestD083MirriGrowsWhenItDamagesACreatureInCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	mirri := effectstest.B12Push(g, opp.ID, "Mirri the Cursed", "Legendary Creature — Vampire Cat", d083Mirri, 3, 2)
	effectstest.AssertKeywords(t, g, mirri, "flying", "first strike", "haste")
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(mirri, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, mirri); p != 4 || th != 3 {
		t.Errorf("Mirri is %d/%d after damaging a creature, want 4/3", p, th)
	}
}

func TestD083MoltenFirebirdReturnsAtEndStepAndSkipsYourDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bird := effectstest.B12Push(g, me.ID, "Molten Firebird", "Creature — Phoenix", d083Firebird, 2, 2)
	effectstest.AssertKeywords(t, g, bird, "flying")
	effectstest.B27Kill(g, bird)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bird) {
		t.Fatal("it came back at once")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Molten Firebird" && c.Owner == me.ID {
				found = true
			}
		}
	})
	if !found {
		t.Error("the Firebird did not return at the beginning of the next end step")
	}
}

func TestD083MoltenFirebirdExilesItselfForFiveMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bird := effectstest.PushCatalogPermanent(g, me.ID, "Molten Firebird", "Creature — Phoenix", d083Firebird, false)
	effectstest.ApaMana(me, "R", "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, bird, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bird) || !effectstest.InExile(g, bird) {
		t.Error("the Firebird was not exiled")
	}
}

func TestD083MycologistMakesSaprolingsAndGainsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	myc := effectstest.PushCatalogPermanent(g, me.ID, "Mycologist", "Creature — Human Druid", d083Mycologist, false)
	effectstest.PutCounters(t, g, myc, "spore", 3)
	effectstest.ApaActivate(t, g, me, myc, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	sap := effectstest.FindBattlefieldByName(g, "Saproling")
	if sap == uuid.Nil {
		t.Fatal("no Saproling was created for three spore counters")
	}
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, myc, 1, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{sap}}); err != nil {
		t.Fatalf("sacrifice a Saproling: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 || g.Battlefield.Contains(sap) {
		t.Errorf("life %d (was %d), Saproling on battlefield %v: want +2 and it gone", me.Life, life, g.Battlefield.Contains(sap))
	}
}

func TestD083PallidMycodermPumpsFungusAndSaprolingCreaturesYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	myc := effectstest.PushCatalogPermanent(g, me.ID, "Pallid Mycoderm", "Creature — Fungus", d083Mycoderm, false)
	effectstest.PutCounters(t, g, myc, "spore", 3)
	effectstest.ApaActivate(t, g, me, myc, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	sap := effectstest.FindBattlefieldByName(g, "Saproling")
	food := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Fodder", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	mycP, mycT := effectstest.PtOf(t, g, myc)
	if err := g.ActivateCatalogAbility(me.ID, myc, 1, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{food}}); err != nil {
		t.Fatalf("sacrifice a Saproling: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, myc); p != mycP+1 || th != mycT+1 {
		t.Errorf("Pallid Mycoderm is %d/%d, want %d/%d", p, th, mycP+1, mycT+1)
	}
	if p, th := effectstest.PtOf(t, g, sap); p != 2 || th != 2 {
		t.Errorf("my other Saproling is %d/%d, want 2/2", p, th)
	}
	if p, _ := effectstest.PtOf(t, g, bear); p != 2 {
		t.Error("a Bear was pumped")
	}
	if p, _ := effectstest.PtOf(t, g, theirs); p != 1 {
		t.Error("an opponent's Saproling was pumped")
	}
}
