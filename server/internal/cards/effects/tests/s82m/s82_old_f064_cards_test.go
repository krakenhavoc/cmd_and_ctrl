package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f064_cards_test.go — gap7 batch f064 (#6479). Each test plays the
// real catalog entry and asserts what its text says.

const (
	f064Elixir   = "d331db6a-21ff-4dec-aa6a-e30bf925ca32"
	f064Seven    = "6d623588-a7b8-4df1-a37f-fe959c4f0e93"
	f064Myojin   = "46376bc5-a18c-4986-99d7-b3707c516c23"
	f064Naturali = "62a3df15-cea3-4e6f-b215-44b2d3028a79"
	f064Vegas    = "2dd61a72-6478-471d-bb74-33adda530176"
	f064Mongoose = "b0c6fd5b-30ff-4348-af8f-52dc13d7b4a6"
)

func f064Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Errorf("%s is not registered", name)
		return
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF064MothHerbElixirCountsAndPaysOff(t *testing.T) {
	f064Full(t, f064Elixir, "Moth Herb Elixir")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	elixir := effectstest.B12Push(g, me.ID, "Moth Herb Elixir", "Artifact", f064Elixir, 0, 0)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(elixir, "acquired taste", 2); err != nil {
			t.Fatal(err)
		}
	})
	life, hand := me.Life, len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, elixir, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d cards, want 2", got)
	}
	if me.Life != life-4+2 {
		t.Errorf("life %d, want %d (lose 4, gain 1 for each of 2 counters)", me.Life, life-2)
	}
	if g.Battlefield.Contains(elixir) {
		t.Error("the Elixir was not sacrificed")
	}
}

func TestF064MothHerbElixirTapsForACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	elixir := effectstest.B12Push(g, me.ID, "Moth Herb Elixir", "Artifact", f064Elixir, 0, 0)
	if err := g.ActivateCatalogAbility(me.ID, elixir, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, elixir, "acquired taste"); got != 1 {
		t.Errorf("%d acquired taste counters, want 1", got)
	}
}

func TestF064MyDeckIsAboutASevenDealsTheChosenNumber(t *testing.T) {
	f064Full(t, f064Seven, "My Deck is About a Seven")
	for _, n := range []int{6, 8} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 9, 20)
		effectstest.FillPool(me, 3)
		effectstest.FillPoolColored(me, "R", 1)
		effectstest.CastFromHandForTest(t, g, me, "My Deck is About a Seven", "Instant", "{3}{R}", f064Seven,
			game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(big)})
		effectstest.PassPriorityAroundTable(t, g)
		if p := effectstest.PayAmountPrompt(g, me.ID); p == nil || p.PayAmount == nil || p.PayAmount.Min != 6 || p.PayAmount.Max != 8 {
			t.Fatalf("number prompt %+v, want 6 to 8", p)
		}
		effectstest.AnswerNumber(t, g, me.ID, n)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.DamageOn(t, g, big); got != n {
			t.Errorf("chose %d: %d damage on the creature", n, got)
		}
	}
}

func TestF064MyojinOfNightsReachAndGrimBetrayalDiscardsThenReturnsThisTurnsCreatures(t *testing.T) {
	f064Full(t, f064Myojin, "Myojin of Night's Reach and Grim Betrayal")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	myojin := effectstest.EnterFromHand(t, g, me.ID, "Myojin of Night's Reach and Grim Betrayal", "Legendary Creature — Spirit", f064Myojin)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, myojin, "indestructible"); got != 0 {
		t.Logf("entered with %d indestructible counters (not cast from hand in this fixture)", got)
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(myojin, "indestructible", 1); err != nil {
			t.Fatal(err)
		}
	})
	creature := effectstest.PutInHand(opp, game.Card{InstanceID: uuid.New(), Name: "Discarded Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	dead := effectstest.B12Creature(g, me.ID, "Dead Bear", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, me.ID, dead)
	if err := g.ActivateCatalogAbility(me.ID, myojin, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(opp.Hand.Cards) != 0 {
		t.Errorf("the opponent has %d cards in hand, want none", len(opp.Hand.Cards))
	}
	for name, id := range map[string]uuid.UUID{"the discarded creature": creature, "the creature that died": dead} {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok || c.Controller != me.ID {
			t.Errorf("%s is not on the battlefield under my control", name)
		}
	}
}

func TestF064NaturalizeThePhyresisDestroysAnOpponentsArtifactOrEnchantment(t *testing.T) {
	f064Full(t, f064Naturali, "Naturalize the Phyresis")
	spec, _ := effects.Lookup(f064Naturali)
	if spec.PoisonTolerance != 1 {
		t.Errorf("poison tolerance %d, want 1", spec.PoisonTolerance)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	mine := effectstest.B12Permanent(g, me.ID, "My Shrine", "Enchantment")
	creature := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Naturalize the Phyresis", "Enchantment", f064Naturali)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil || effectstest.HasID(p.PickTargetCards, mine) || effectstest.HasID(p.PickTargetCards, creature) || !effectstest.HasID(p.PickTargetCards, rock) {
		t.Fatalf("pick offered %+v: only an opponent's artifact or enchantment", p)
	}
	effectstest.PickCard(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) || !g.Battlefield.Contains(mine) {
		t.Error("the wrong permanent was destroyed")
	}
}

func TestF064NimMongooseEntersTappedAndGrowsWithThreshold(t *testing.T) {
	f064Full(t, f064Mongoose, "Nim Mongoose")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mongoose := effectstest.EnterFromHand(t, g, me.ID, "Nim Mongoose", "Creature — Zombie Mongoose", f064Mongoose)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, mongoose) {
		t.Error("it did not enter tapped")
	}
	if !effectstest.HasEffectiveAbility(t, g, mongoose, "shroud") {
		t.Error("it has no shroud")
	}
	effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	effectstest.B12Permanent(g, me.ID, "Rock B", "Artifact")
	base := effectstest.EffectivePower(t, g, mongoose)
	for i := 0; i < 7; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	}
	mill := func(n int) {
		g.WithWriteLock(func() {
			if err := g.MillNForEffect(me.ID, n); err != nil {
				t.Fatal(err)
			}
		})
	}
	size := len(me.Graveyard.Cards)
	mill(6 - size)
	if got := effectstest.EffectivePower(t, g, mongoose); got != base {
		t.Errorf("power %d with six cards in the graveyard, want %d", got, base)
	}
	mill(1)
	if got := effectstest.EffectivePower(t, g, mongoose); got != base+2 {
		t.Errorf("power %d with seven cards and two artifacts, want %d", got, base+2)
	}
}

func TestF064NightOutInVegasOffersEachBulletOnce(t *testing.T) {
	f064Full(t, f064Vegas, "Night Out in Vegas")
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	vegas := effectstest.B12Push(g, me.ID, "Night Out in Vegas", "Enchantment", f064Vegas, 0, 0)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3}, 0) // Buffet
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.ChooseModeNow(t, g, me.ID, []int{1, 2, 3}, 1) // See a Show; Buffet can't be chosen again
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B43TokensNamed(g, me.ID, "Food"); got != 3 {
		t.Errorf("%d Foods, want 3", got)
	}
	if got := effectstest.B43TokensNamed(g, me.ID, "Performer"); got != 2 {
		t.Errorf("%d Performers, want 2", got)
	}
	if !g.Battlefield.Contains(vegas) {
		t.Error("Night Out in Vegas left the battlefield")
	}
}

const f064Norin = "9f47b337-ef45-4936-9dfa-b64289e5f422"

func f064NorinTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	norin := effectstest.B12Push(g, me.ID, "Norin and Feldon", "Legendary Creature — Human Warrior Artificer", f064Norin, 2, 2)
	grave := effectstest.PushCatalogGraveyardCard(me, "Graveyard Bear", "Creature — Bear", "bbbbbbbb-0000-0000-0000-00000000f064", 2, 2)
	effectstest.PushGraveyardCardTyped(me, "Graveyard Sorcery", "Sorcery")
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.ActivateCatalogAbility(me.ID, norin, 0, game.ActivateAbilityParams{Strict: true,
		Targets: effectstest.CardTarget(grave)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, grave
}

func TestF064NorinAndFeldonCopiesAGraveyardCreatureAsAnArtifactWithHaste(t *testing.T) {
	f064Full(t, f064Norin, "Norin and Feldon")
	g, me, grave := f064NorinTable(t)
	tok := effectstest.BattlefieldTokenNamed(t, g, "Graveyard Bear")
	eff := effectstest.LayeredCard(t, g, tok.InstanceID).Effective()
	if !effects.HasFold(eff.Types, "Artifact") || !effects.HasFold(eff.Types, "Creature") {
		t.Errorf("the token's types %v, want an artifact creature", eff.Types)
	}
	if !effectstest.HasEffectiveAbility(t, g, tok.InstanceID, "haste") {
		t.Error("the token has no haste")
	}
	if !me.Graveyard.Contains(grave) {
		t.Error("the original card left the graveyard")
	}
	effectstest.AdvanceToMain(t, g)
}

func TestF064NorinAndFeldonTokenIsExiledWhenAPlayerCastsASpell(t *testing.T) {
	g, me, _ := f064NorinTable(t)
	tok := effectstest.BattlefieldTokenNamed(t, g, "Graveyard Bear").InstanceID
	effectstest.CastCatalogSpell(t, g, "Plain Instant", "Instant", "bbbbbbbb-0000-0000-0000-000000000011", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(tok) {
		t.Error("the token is still on the battlefield after a spell was cast")
	}
	_ = me
}

func TestF064NorinAndFeldonTokenIsExiledWhenACreatureAttacks(t *testing.T) {
	g, me, _ := f064NorinTable(t)
	tok := effectstest.BattlefieldTokenNamed(t, g, "Graveyard Bear").InstanceID
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, attacker)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(tok) {
		t.Error("the token is still on the battlefield after a creature attacked")
	}
}
