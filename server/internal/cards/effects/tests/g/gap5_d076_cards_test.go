package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap5_d076_cards_test.go — Dissension, S82 gap batch d076 (#5598). Every
// test plays the real catalog entry through the engine.

const (
	d076Silence   = "ec45caf7-2051-463d-bf70-3dda671d6ce2"
	d076Twinstrik = "6d890c2a-2ed7-429d-a2b2-d261397f838d"
	d076Ghoul     = "c45562ce-5d1a-4ad4-82f8-92199520ae87"
	d076Intuition = "0be157fa-b2d3-415e-acb0-173fd1603fde"
	d076Archive   = "e2998b41-0822-4e9c-b8b1-f47c400176e9"
	d076Weight    = "722324de-3e77-4a22-aa07-7f8a21be76c2"
	d076Writ      = "1ea7f839-e3b8-4aff-b850-c0a98b06ae14"
)

func TestGap5D076EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{d076Silence, d076Twinstrik, d076Ghoul, d076Intuition, d076Archive, d076Weight, d076Writ} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func TestGap5D076SwiftSilenceCountersEveryOtherSpellAndDrawsForEach(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	life, mine := me.Life, me.Life
	_ = mine
	effectstest.B10OpponentCastsBolt(t, g, opp, effectstest.PlayerTarget(me.ID))
	effectstest.B10OpponentCastsBolt(t, g, opp, effectstest.PlayerTarget(me.ID))
	hand := len(me.Hand.Cards)
	effectstest.CastCatalogSpell(t, g, "Swift Silence", "Instant", d076Silence, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("a Bolt resolved: life %d → %d", life, me.Life)
	}
	if len(me.Hand.Cards) != hand+2 {
		t.Errorf("hand %d → %d, want +2 (one card for each spell countered)", hand, len(me.Hand.Cards))
	}
}

func TestGap5D076SwiftSilenceWithNothingElseOnTheStackDrawsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hand := len(me.Hand.Cards)
	effectstest.CastCatalogSpell(t, g, "Swift Silence", "Instant", d076Silence, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != hand {
		t.Errorf("hand %d → %d, want unchanged", hand, len(me.Hand.Cards))
	}
}

func TestGap5D076TwinstrikeDamagesOrDestroysWhenHellbent(t *testing.T) {
	for _, hellbent := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		a := effectstest.B12Creature(g, opp.ID, "Big A", "Creature — Ox", 3, 9)
		b := effectstest.B12Creature(g, opp.ID, "Big B", "Creature — Ox", 3, 9)
		effectstest.AdvanceToMain(t, g)
		me.Hand.Cards = nil
		if !hellbent {
			effectstest.PushCatalogHandCard(me, "Held", "Instant", "")
		}
		effectstest.CastCatalogSpell(t, g, "Twinstrike", "Instant", d076Twinstrik, effectstest.CardTargets(a, b))
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{a, b} {
			if hellbent && g.Battlefield.Contains(id) {
				t.Error("hellbent: a target survived")
			}
			if !hellbent {
				if !g.Battlefield.Contains(id) {
					t.Error("a target with 9 toughness died to 2 damage")
				} else if m := effectstest.DamageOn(t, g, id); m != 2 {
					t.Errorf("a target has %d damage, want 2", m)
				}
			}
		}
	}
}

func TestGap5D076VesperGhoulPaysALifeForAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ghoul := effectstest.B12Push(g, me.ID, "Vesper Ghoul", "Creature — Zombie Druid", d076Ghoul, 1, 1)
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	if err := g.ActivateManaAbility(me.ID, ghoul, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err != nil {
		t.Fatal(err)
	}
	if n := me.ManaPool.CountColor("R"); n != 1 || me.ManaPool.Total() != 1 {
		t.Errorf("pool holds %d red of %d, want 1 of 1", n, me.ManaPool.Total())
	}
	if me.Life != life-1 {
		t.Errorf("life %d → %d, want 1 paid", life, me.Life)
	}
	if err := g.ActivateManaAbility(me.ID, ghoul, 0, game.ManaAbilityParams{Colors: []string{"R"}}); err == nil {
		t.Error("the Ghoul activated while tapped")
	}
}

func TestGap5D076VigeanIntuitionTakesEveryCardOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var lands, others []uuid.UUID
	for i := 0; i < 2; i++ {
		id := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		others = append(others, id)
	}
	for i := 0; i < 2; i++ {
		id := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		lands = append(lands, id)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Vigean Intuition", "Instant", d076Intuition, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 6) // Land
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range lands {
		if !me.Hand.Contains(id) {
			t.Error("a land card was not put into the hand")
		}
	}
	for _, id := range others {
		if !me.Graveyard.Contains(id) {
			t.Error("a non-land card was not put into the graveyard")
		}
	}
}

func TestGap5D076WalkingArchiveDrawsForTheUpkeepsPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	archive := effectstest.CastCatalogSpell(t, g, "Walking Archive", "Artifact Creature — Golem", d076Archive, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, archive, game.CounterPlusOne); got != 1 {
		t.Fatalf("%d +1/+1 counters on entering, want 1", got)
	}
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(archive, game.CounterPlusOne, 1) })
	effectstest.AdvanceToNextSeatsTurn(t, g)
	handMe, handOpp := len(me.Hand.Cards), len(opp.Hand.Cards)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if len(opp.Hand.Cards) != handOpp+2 {
		t.Errorf("the upkeep's player: hand %d → %d, want +2 (two counters)", handOpp, len(opp.Hand.Cards))
	}
	if len(me.Hand.Cards) != handMe {
		t.Errorf("the Archive's controller drew in the opponent's upkeep: hand %d → %d", handMe, len(me.Hand.Cards))
	}
	// Pump: {2}{W}{U} adds a counter.
	effectstest.ApaMana(me, "W", "U", "C", "C")
	effectstest.ApaActivate(t, g, me, archive, 0, game.ActivateAbilityParams{})
	if got := effectstest.CountersOn(g, archive, game.CounterPlusOne); got != 3 {
		t.Errorf("%d counters after the pump, want 3", got)
	}
}

func TestGap5D076WeightOfSpiresCountsNonbasicLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Ox", 2, 9)
	effectstest.PushLandFor(g, opp.ID, "Plains", "Basic Land — Plains")
	effectstest.PushLandFor(g, opp.ID, "Breeding Pool", "Land — Forest Island")
	effectstest.PushLandFor(g, opp.ID, "Hallowed Fountain", "Land — Plains Island")
	effectstest.PushLandFor(g, me.ID, "My Gate", "Land")
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Weight of Spires", "Instant", d076Weight, effectstest.CardTarget(victim))
	effectstest.PassPriorityAroundTable(t, g)
	if m := effectstest.DamageOn(t, g, victim); m != 2 {
		t.Errorf("the creature has %d damage, want 2 (two nonbasic lands its controller controls)", m)
	}
}

func TestGap5D076WritOfPassageMakesAWeakAttackerUnblockable(t *testing.T) {
	for _, power := range []int{2, 3} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.SeatsForCombat(g)
		attacker := effectstest.BrCreature(g, me.ID, "Attacker", "Creature — Bear", power, 2)
		blocker := effectstest.BrCreature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
		effectstest.AdvanceToMain(t, g)
		effectstest.AuraCast(t, g, "Writ of Passage", d076Writ, attacker)
		effectstest.BrAttack(t, g, attacker)
		effectstest.PassPriorityAroundTable(t, g)
		err := effectstest.ReqBlock(t, g, attacker, blocker)
		if power <= 2 {
			effectstest.BrRefusal(t, err, game.BlockReasonCantBeBlocked)
		} else if err != nil {
			t.Errorf("power %d: the attacker could not be blocked: %v", power, err)
		}
	}
}

func TestGap5D076WritOfPassageForecastIsOncePerUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	card := effectstest.HandCardFull(me, "Writ of Passage", "Enchantment — Aura", "{U}", d076Writ, []string{"U"})
	small := effectstest.BrCreature(g, me.ID, "Small", "Creature — Bear", 2, 2)
	big := effectstest.BrCreature(g, me.ID, "Big", "Creature — Ogre", 4, 4)
	_ = opp
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.FillPoolColored(me, "U", 1)
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(big)}); err == nil {
		t.Fatal("a creature with power 4 was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(small)}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HandHasID(me, card) {
		t.Error("the forecast card left the hand")
	}
	if effectstest.RestrictionsOf(t, g, small)&game.CantBeBlocked == 0 {
		t.Error("the target can still be blocked")
	}
}
