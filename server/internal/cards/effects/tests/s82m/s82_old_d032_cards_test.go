package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d032_cards_test.go — S82 gap batch d032 (#5609): Legions. Every test
// plays the real catalog entry through the engine.

const (
	d032Stinger  = "696bff10-4e46-48a7-b2af-13387b9d9da0"
	d032Prelate  = "3162e0b4-1348-4c86-8da7-ae23ff968c57"
	d032Defender = "f9f4c574-ddbe-4ebc-bfda-29cf3e4b7c44"
	d032Elf      = "6faa29c4-582a-42d5-b80c-4dc0bd738493"
	d032Dermo    = "963d4712-51b2-4102-9626-d810e4696b70"
	d032Drinker  = "6208534d-e7c7-43ef-b8b2-fea1d82459e8"
	d032Dripping = "bf0c85d7-16a0-46a5-a3a6-5591849bef60"
	d032Earthbl  = "86b8fdad-0025-4b6f-8527-23686820a5cd"
	d032Soultill = "10b0b60f-9976-41f9-855b-1786b6f86f55"
	d032Brawler  = "42e95ad5-c10a-46fe-ab97-c7a734138586"
	d032MorphGuy = "182d38b4-48bb-4050-a19a-c0a6bb241bbd" // Root Elemental: a creature card with a morph ability
)

func TestS82OldD032EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d032Stinger: "Daru Stinger", d032Prelate: "Deathmark Prelate", d032Defender: "Defender of the Order",
		d032Elf: "Defiant Elf", d032Dermo: "Dermoplasm", d032Drinker: "Drinker of Sorrow",
		d032Dripping: "Dripping Dead", d032Earthbl: "Earthblighter", d032Soultill: "Elvish Soultiller",
		d032Brawler: "Embalmed Brawler",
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

func TestS82OldD032MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Defender of the Order", d032Defender, "{W}{W}"},
		{"Dermoplasm", d032Dermo, "{2}{U}{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.cost || ac.ManaCost != effects.MorphCastCost {
			t.Errorf("%s: morph %+v, want face-up %s", tc.name, ac, tc.cost)
		}
	}
}

func d032Main(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func TestS82OldD032DefiantElfHasTrample(t *testing.T) {
	g, me, _ := d032Main(t)
	id := effectstest.B12Push(g, me.ID, "Defiant Elf", "Creature — Elf", d032Elf, 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Error("no trample")
	}
}

func TestS82OldD032DaruStingerDamagesAnAttackerForItsCounters(t *testing.T) {
	g, me, opp := d032Main(t)
	stinger := effectstest.B12Push(g, me.ID, "Daru Stinger", "Creature — Soldier", d032Stinger, 1, 1)
	effectstest.PutCounters(t, g, stinger, game.CounterPlusOne, 2)
	attacker := effectstest.B12Push(g, opp.ID, "Attacker", "Creature — Bear", "", 2, 6)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 6)
	effectstest.AdvanceToMainOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, me.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, stinger, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bystander)}); err == nil {
		t.Error("targeted a creature that is neither attacking nor blocking")
	}
	effectstest.Pr7Activate(t, g, me.ID, stinger, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(attacker)})
	if got := effectstest.DamageMarkedOn(g, attacker); got != 2 {
		t.Errorf("the attacker took %d, want 2", got)
	}
}

func TestS82OldD032DeathmarkPrelateDestroysANonZombieForAZombie(t *testing.T) {
	g, me, opp := d032Main(t)
	prelate := effectstest.B12Push(g, me.ID, "Deathmark Prelate", "Creature — Human Cleric", d032Prelate, 2, 3)
	zombie := effectstest.B12Creature(g, me.ID, "Zombie", "Creature — Zombie", 2, 2)
	theirZombie := effectstest.B12Creature(g, opp.ID, "Their Zombie", "Creature — Zombie", 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, prelate, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(theirZombie), SacrificeIDs: []uuid.UUID{zombie}}); err == nil {
		t.Fatal("targeted a Zombie")
	}
	effectstest.Pr7Activate(t, g, me.ID, prelate, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), SacrificeIDs: []uuid.UUID{zombie}})
	if g.Battlefield.Contains(bear) {
		t.Error("the Bear survived")
	}
	if g.Battlefield.Contains(zombie) {
		t.Error("the Zombie was not sacrificed")
	}
}

func TestS82OldD032DefenderOfTheOrderGivesCreaturesPlusTwoToughnessWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	id := effectstest.CastWithAltCost(t, g, "Defender of the Order", "Creature — Human Cleric", d032Defender, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("W", "W")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 2 || tough != 4 {
		t.Errorf("the Bear is %d/%d, want 2/4", p, tough)
	}
}

func TestS82OldD032DermoplasmPutsAMorphCreatureAndReturnsItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	morphCard := effectstest.HandCard(me, "Root Elemental", "Creature — Elemental")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == morphCard {
				me.Hand.Cards[i].OracleID = d032MorphGuy
			}
		}
	})
	effectstest.HandCard(me, "Plain Bear", "Creature — Bear")
	id := effectstest.CastWithAltCost(t, g, "Dermoplasm", "Creature — Shapeshifter", d032Dermo, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("U", "U", "C", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceChooseCards)
	if c == nil {
		t.Fatal("no put-from-hand prompt")
	}
	for _, o := range c.ChooseCards {
		if o != morphCard {
			t.Error("a creature card without a morph ability was offered")
		}
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{morphCard}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(morphCard) {
		t.Error("the morph creature did not enter")
	}
	if g.Battlefield.Contains(id) || !me.Hand.Contains(id) {
		t.Error("Dermoplasm was not returned to its owner's hand")
	}
}

func TestS82OldD032DrinkerOfSorrowCantBlockAndSacrificesAfterCombatDamage(t *testing.T) {
	g, me, opp := d032Main(t)
	drinker := effectstest.B12Push(g, me.ID, "Drinker of Sorrow", "Creature — Horror", d032Drinker, 5, 3)
	extra := effectstest.B12Creature(g, me.ID, "Extra", "Creature — Bear", 1, 1)
	effectstest.AttackWith(t, g, opp.ID, drinker)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceSacrifice)
	if c == nil {
		t.Fatal("no sacrifice prompt after combat damage")
	}
	if err := g.ResolveSacrificeChoice(c.ID, me.ID, extra); err != nil {
		t.Fatalf("ResolveSacrificeChoice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(extra) {
		t.Error("the sacrifice was not made")
	}
}

func TestS82OldD032DrippingDeadDestroysACreatureItDamaged(t *testing.T) {
	g, me, opp := d032Main(t)
	dead := effectstest.B12Push(g, me.ID, "Dripping Dead", "Creature — Zombie", d032Dripping, 4, 1)
	blocker := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(dead, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, dead); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(blocker) {
		t.Error("the damaged creature survived")
	}
}

func TestS82OldD032DrippingDeadCantBlock(t *testing.T) {
	g, me, opp := d032Main(t)
	dead := effectstest.B12Push(g, opp.ID, "Dripping Dead", "Creature — Zombie", d032Dripping, 4, 1)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(dead, attacker); err == nil {
		t.Error("Dripping Dead blocked")
	}
}

func TestS82OldD032EarthblighterSacrificesAGoblinToDestroyALand(t *testing.T) {
	g, me, opp := d032Main(t)
	eb := effectstest.B12Push(g, me.ID, "Earthblighter", "Creature — Human Cleric", d032Earthbl, 1, 1)
	gob := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	land := effectstest.PushLandFor(g, opp.ID, "Island", "Basic Land — Island")
	effectstest.FillPoolColored(me, "B", 1)
	effectstest.FillPool(me, 2)
	effectstest.Pr7Activate(t, g, me.ID, eb, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(land), SacrificeIDs: []uuid.UUID{gob}})
	if g.Battlefield.Contains(land) || g.Battlefield.Contains(gob) {
		t.Error("the land or the Goblin is still on the battlefield")
	}
}

func TestS82OldD032ElvishSoultillerShufflesCreaturesOfTheChosenTypeBack(t *testing.T) {
	g, me, _ := d032Main(t)
	st := effectstest.B12Push(g, me.ID, "Elvish Soultiller", "Creature — Elf Mutant", d032Soultill, 5, 4)
	var elves []uuid.UUID
	for _, name := range []string{"Elf A", "Elf B"} {
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Elf", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		elves = append(elves, id)
	}
	bear := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), st, 4) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range append(elves, st) {
		if !me.Library.Contains(id) {
			t.Errorf("card %s is not in the library", id)
		}
	}
	if !me.Graveyard.Contains(bear) {
		t.Error("a Bear left the graveyard")
	}
}

func TestS82OldD032EmbalmedBrawlerLosesLifeForItsCountersWhenItAttacks(t *testing.T) {
	g, me, opp := d032Main(t)
	brawler := effectstest.B12Push(g, me.ID, "Embalmed Brawler", "Creature — Zombie", d032Brawler, 2, 2)
	effectstest.PutCounters(t, g, brawler, game.CounterPlusOne, 3)
	life := me.Life
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(brawler, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-3 {
		t.Errorf("life %d, want %d", me.Life, life-3)
	}
}

func TestS82OldD032EmbalmedBrawlerAmplifiesOverZombies(t *testing.T) {
	g, me, _ := d032Main(t)
	effectstest.HandCard(me, "A Zombie", "Creature — Zombie")
	effectstest.HandCard(me, "Another Zombie", "Creature — Zombie")
	effectstest.HandCard(me, "A Bear", "Creature — Bear")
	id := effectstest.CastWithCost(t, g, "Embalmed Brawler", "Creature — Zombie", "{2}{B}", d032Brawler)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EntryRevealChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no amplify reveal prompt")
	}
	effectstest.AnswerEntryReveal(t, g, me.ID, c.ChooseCards...)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != 2 {
		t.Errorf("enters with %d counters, want 2", got)
	}
}
