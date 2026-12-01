package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c021_cards_test.go — S82 OLD gap batch c021 (#5580, #5583, #5585,
// #5586, #5587, #5588, #5589, #5590). Every test plays the real catalog entry
// through the engine.

const (
	oldC021SpinIntoMyth   = "4a4cf6e2-8673-45b8-bc21-cd030f312cd1"
	oldC021MindSludge     = "86e64a29-6ed1-451b-a114-f74341322eeb"
	oldC021Baloth         = "6189cd17-61aa-420a-ba53-5ddaf2bbc2ba"
	oldC021Thresher       = "76bdc626-f51b-420a-ac5c-5ab33772fabe"
	oldC021GloryOfWarfare = "a73757e5-3430-42ed-8d1a-922c414c7f21"
	oldC021SludgeStrider  = "fe0d73b6-39eb-49cc-932b-f443d7638176"
	oldC021BullCerodon    = "363f5ed8-a7a0-4cde-b09d-9baa26bad347"
	oldC021Rockslide      = "c848a9d8-40d5-498d-9da9-e71a9ddeb5ab"
	oldC021FormOfDragon   = "7b389f2b-fddc-46fb-85d5-4470565323f3"
	oldC021Mimic          = "0af189d3-4de1-483e-aac4-dd5d51a57d9c"
)

func TestOldC021CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC021SpinIntoMyth: "Spin into Myth", oldC021MindSludge: "Mind Sludge", oldC021Baloth: "Enormous Baloth",
		oldC021Thresher: "Arsenal Thresher", oldC021GloryOfWarfare: "Glory of Warfare", oldC021SludgeStrider: "Sludge Strider",
		oldC021BullCerodon: "Bull Cerodon", oldC021Rockslide: "Rockslide Elemental", oldC021FormOfDragon: "Form of the Dragon",
		oldC021Mimic: "Battlegate Mimic",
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

func oldC021Swamps(g *game.Game, owner uuid.UUID, n int) {
	for i := 0; i < n; i++ {
		effectstest.PushTestPermanent(g, owner, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	}
}

func TestOldC021MindSludgeDiscardsOneCardPerSwamp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	oldC021Swamps(g, me.ID, 3)
	// An opponent's Swamps are not yours.
	oldC021Swamps(g, opp.ID, 2)
	var cards []uuid.UUID
	for i := 0; i < 5; i++ {
		cards = append(cards, effectstest.PushCatalogHandCard(opp, "Spare", "Instant", ""))
	}
	effectstest.CastCatalogSpell(t, g, "Mind Sludge", "Sorcery", oldC021MindSludge, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if owed := effectstest.DiscardOwed(g, opp.ID); owed != 3 {
		t.Fatalf("the target owes %d discards, want 3 (one per Swamp you control)", owed)
	}
	effectstest.AnswerDiscard(t, g, opp.ID, cards[0], cards[1], cards[2])
	for i, id := range cards {
		if want := i < 3; opp.Graveyard.Contains(id) != want {
			t.Errorf("card %d discarded = %v, want %v", i, !want, want)
		}
	}
}

func TestOldC021MindSludgeWithNoSwampDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	effectstest.PushCatalogHandCard(opp, "Spare", "Instant", "")
	effectstest.CastCatalogSpell(t, g, "Mind Sludge", "Sorcery", oldC021MindSludge, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if owed := effectstest.DiscardOwed(g, opp.ID); owed != 0 {
		t.Errorf("with no Swamp the target owes %d discards", owed)
	}
}

func TestOldC021BullCerodonHasVigilanceAndHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "Bull Cerodon", "Creature — Beast", oldC021BullCerodon, 5, 5)
	effectstest.AssertKeywords(t, g, id, "vigilance", "haste")
	if p, th := effectstest.PtOf(t, g, id); p != 5 || th != 5 {
		t.Errorf("Bull Cerodon is %d/%d, want 5/5", p, th)
	}
}

func TestOldC021RockslideElementalGrowsWheneverAnotherCreatureDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.B12Push(g, me.ID, "Rockslide Elemental", "Creature — Elemental", oldC021Rockslide, 1, 1)
	effectstest.AssertKeywords(t, g, rock, "first strike")
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.B27Kill(g, victim)
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, rock); p != 2 || th != 2 {
		t.Fatalf("Rockslide Elemental is %d/%d after another creature died, want 2/2", p, th)
	}
	// Declined: no counter.
	victim2 := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.B27Kill(g, victim2)
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, rock); p != 2 {
		t.Errorf("a declined trigger still grew it to power %d", p)
	}
}

func TestOldC021RockslideElementalDoesNotCountItsOwnDeath(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rock := effectstest.B12Push(g, me.ID, "Rockslide Elemental", "Creature — Elemental", oldC021Rockslide, 1, 1)
	effectstest.B27Kill(g, rock)
	g.RunStateChecksForTest()
	if effectstest.B19HasTriggerPromptFor(g, me.ID) {
		t.Error("it asked about its own death")
	}
}

func TestOldC021BattlegateMimicNeedsASpellThatIsRedAndWhite(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	mimic := effectstest.B12Push(g, me.ID, "Battlegate Mimic", "Creature — Shapeshifter", oldC021Mimic, 2, 1)
	oldC021CastSpell(t, g, me, "Red Spell", []string{"R"})
	if p, _ := effectstest.PtOf(t, g, mimic); p != 2 {
		t.Fatalf("a red spell changed the Mimic to power %d", p)
	}
	oldC021CastSpell(t, g, me, "Gold Spell", []string{"R", "W"})
	if p, th := effectstest.PtOf(t, g, mimic); p != 4 || th != 2 {
		t.Errorf("Battlegate Mimic is %d/%d, want 4/2", p, th)
	}
	effectstest.AssertKeywords(t, g, mimic, "first strike")
}

func oldC021CastSpell(t *testing.T, g *game.Game, me *game.Player, name string, colors []string) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Instant", Colors: colors, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldC021GloryOfWarfareFollowsWhoseTurnItIs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Glory of Warfare", "Enchantment", oldC021GloryOfWarfare, false)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Theirs", "Creature — Bear", 2, 2)
	check := func(when string, wantP, wantT int) {
		t.Helper()
		if p, th := effectstest.PtOf(t, g, mine); p != wantP || th != wantT {
			t.Errorf("%s: your creature is %d/%d, want %d/%d", when, p, th, wantP, wantT)
		}
		if p, th := effectstest.PtOf(t, g, theirs); p != 2 || th != 2 {
			t.Errorf("%s: an opponent's creature is %d/%d, want 2/2", when, p, th)
		}
	}
	if g.Seats[g.Turn.ActiveSeat].ID == me.ID {
		check("your turn", 4, 2)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.AdvanceTo(t, g, game.StepDraw)
		check("another player's turn", 2, 4)
	} else {
		check("another player's turn", 2, 4)
	}
}

func TestOldC021SludgeStriderDrainsWhenAnotherArtifactEntersOrLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	effectstest.B12Push(g, me.ID, "Sludge Strider", "Artifact Creature — Insect", oldC021SludgeStrider, 3, 3)
	myLife, oppLife := me.Life, opp.Life

	// Another artifact enters: pay {1}, the target player loses 1, you gain 1.
	widget := effectstest.CastCatalogSpell(t, g, "Widget", "Artifact", "", nil)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "C")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if opp.Life != oppLife-1 || me.Life != myLife+1 {
		t.Fatalf("after the enter trigger: you %d (was %d), they %d (was %d)", me.Life, myLife, opp.Life, oppLife)
	}

	// It leaves: declined, nothing happens.
	effectstest.P1Destroy(t, g, widget)
	g.RunStateChecksForTest()
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if opp.Life != oppLife-1 || me.Life != myLife+1 {
		t.Errorf("a declined payment changed life: you %d, they %d", me.Life, opp.Life)
	}
}

func TestOldC021SludgeStriderIgnoresAnOpponentsArtifactAndNonArtifacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	effectstest.B12Push(g, me.ID, "Sludge Strider", "Artifact Creature — Insect", oldC021SludgeStrider, 3, 3)
	effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Widget", TypeLine: "Artifact"})
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil || effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("an opponent's artifact or a nonartifact triggered it")
	}
}

func TestOldC021ArsenalThresherEntersWithACounterPerArtifactRevealed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	a1 := effectstest.PushCatalogHandCard(me, "Artifact One", "Artifact", "")
	a2 := effectstest.PushCatalogHandCard(me, "Artifact Two", "Artifact Creature — Golem", "")
	nonArtifact := effectstest.PushCatalogHandCard(me, "Not An Artifact", "Instant", "")
	id := effectstest.B38CastCreature(t, g, "Arsenal Thresher", "Artifact Creature — Construct", oldC021Thresher, 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryRevealFromHand, me.ID)
	if c == nil {
		t.Fatal("no reveal prompt")
	}
	if err := g.ResolveEntryCardChoice(c.ID, me.ID, []uuid.UUID{nonArtifact}); err == nil {
		t.Error("a nonartifact card was accepted as a reveal")
	}
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryRevealFromHand, me.ID, a1, a2)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("Arsenal Thresher did not enter")
	}
	if p, th := effectstest.PtOf(t, g, id); p != 4 || th != 4 {
		t.Errorf("Arsenal Thresher is %d/%d after revealing two artifacts, want 4/4", p, th)
	}
	if !me.Hand.Contains(a1) || !me.Hand.Contains(a2) {
		t.Error("revealed cards left the hand")
	}
}

func TestOldC021ArsenalThresherMayRevealNone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogHandCard(me, "Artifact One", "Artifact", "")
	id := effectstest.B38CastCreature(t, g, "Arsenal Thresher", "Artifact Creature — Construct", oldC021Thresher, 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntryRevealFromHand, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, id); p != 2 || th != 2 {
		t.Errorf("Arsenal Thresher is %d/%d after revealing none, want 2/2", p, th)
	}
}

func TestOldC021FormOfTheDragonSetsLifeToFiveAtEveryEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Form of the Dragon", "Enchantment", oldC021FormOfDragon, false)
	me.Life = 17
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 5 {
		t.Errorf("life is %d at the end step, want 5", me.Life)
	}
	me.Life = 2
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 5 {
		t.Errorf("life is %d at the next player's end step, want 5 (a gain from 2)", me.Life)
	}
}

func TestOldC021FormOfTheDragonOnlyKeepsFlyersFromAttackingYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.PushCatalogPermanent(g, me.ID, "Form of the Dragon", "Enchantment", oldC021FormOfDragon, false)
	walker := effectstest.B12Creature(g, opp.ID, "Walker", "Creature — Bear", 2, 2)
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Flier", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	if err := g.Clone().DeclareAttacker(walker, me.ID); err == nil {
		t.Error("a creature without flying attacked the controller")
	}
	if err := g.Clone().DeclareAttacker(flier, me.ID); err != nil {
		t.Errorf("a creature with flying could not attack the controller: %v", err)
	}
	if err := g.Clone().DeclareAttacker(walker, third.ID); err != nil {
		t.Errorf("a creature without flying could not attack another player: %v", err)
	}
}

func TestOldC021SpinIntoMythTucksTheCreatureAndFatesealsAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.TopLibraryCard(opp, "Top One", "Instant")
	effectstest.TopLibraryCard(opp, "Top Two", "Instant")
	effectstest.CastCatalogSpell(t, g, "Spin into Myth", "Instant", oldC021SpinIntoMyth, effectstest.CardRefs(victim))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	if g.Battlefield.Contains(victim) {
		t.Fatal("the target stayed on the battlefield")
	}
	c := effectstest.ScryChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no fateseal prompt")
	}
	if c.Reason != "Fateseal 2" || len(c.ScryCards) != 2 {
		t.Fatalf("prompt %q over %d cards, want Fateseal 2 over 2", c.Reason, len(c.ScryCards))
	}
	if c.ScryCards[0] != victim {
		t.Fatalf("the tucked creature is not on top: %v", c.ScryCards)
	}
	// Bottom the tucked creature, keep the other on top.
	if err := g.ResolveScry(c.ID, me.ID, []uuid.UUID{c.ScryCards[0]}, []uuid.UUID{c.ScryCards[1]}); err != nil {
		t.Fatalf("ResolveScry: %v", err)
	}
	if opp.Library.Cards[0].InstanceID != victim {
		t.Error("the tucked creature is not at the bottom of its owner's library")
	}
	if opp.Library.Cards[len(opp.Library.Cards)-1].InstanceID != c.ScryCards[1] {
		t.Error("the card kept on top is not on top")
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) != nil {
		t.Error("the fateseal prompt is still open")
	}
}
