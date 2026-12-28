package testscm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_cards_x148_test.go pins the S82 GAP7 f148 cards (#6479, seam
// S7-08): Lackey Recycler, Mandatory Friendship Shackles, Midlife Upgrade,
// Neural Network, Oaken Power Suit, Optical Optimizer, Overt Operative, Pet
// Project, Quick-Stick Lick Trick and Rapid Prototyper.

const (
	f148LackeyRecycler              = "5ba61e0b-67c9-4514-8cca-6194f1a49cb3"
	f148MandatoryFriendshipShackles = "2759ad58-23ed-42b5-9d8a-c7052fe6ba2a"
	f148MidlifeUpgrade              = "85670a50-91ba-428f-bd18-3240a93da040"
	f148NeuralNetwork               = "276114c5-87bb-4279-ba74-230ac60c5411"
	f148OakenPowerSuit              = "8696b4a0-b8c3-43e5-a2d8-eba69677760d"
	f148OpticalOptimizer            = "e0679009-36f0-48ba-ae1a-d12091a4c700"
	f148OvertOperative              = "391df15f-e346-46aa-8987-56dfb18c1844"
	f148PetProject                  = "9eb767ec-9770-4401-bc41-071a16187ed8"
	f148QuickStickLickTrick         = "4877c6ac-9381-4c8c-9f7d-145fc685074d"
	f148RapidPrototyper             = "2b60648f-223a-4da7-9cf5-368614e79b5d"
)

// f148Answers are the scripted answers f148Settle gives, each list in order.
type f148Answers struct {
	options   []int // option picks (sprockets, may questions), by index
	cranks    [][]uuid.UUID
	targets   [][]game.TargetRef
	sacrifice [][]uuid.UUID // own_permanents picks; nil declines
	confirm   []bool
	discard   bool // answer a discard prompt with the first card
}

// f148Settle answers the open questions from `a` and passes priority until
// the stack is empty. A question it has no answer for fails the test.
func f148Settle(t *testing.T, g *game.Game, a *f148Answers) {
	t.Helper()
	for i := 0; i < 256; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open != nil {
			var err error
			switch open.Kind {
			case game.PendingChoiceTriggerOrder:
				err = g.ResolveTriggerOrder(open.ID, open.Chooser, append([]uuid.UUID(nil), open.TriggerOrderIDs...))
			case game.PendingChoiceOptionPick:
				if len(a.options) == 0 {
					t.Fatalf("unexpected option pick %v", open.PickOptions)
				}
				err = g.ResolveOptionPick(open.ID, open.Chooser, a.options[0])
				a.options = a.options[1:]
			case game.PendingChoiceChooseCards:
				if len(a.cranks) == 0 && a.discard {
					err = g.ResolveChooseCards(open.ID, open.Chooser, open.ChooseCards[:1])
					break
				}
				if len(a.cranks) == 0 {
					t.Fatalf("unexpected choose_cards %v", open.ChooseCards)
				}
				err = g.ResolveChooseCards(open.ID, open.Chooser, a.cranks[0])
				a.cranks = a.cranks[1:]
			case game.PendingChoicePickTarget:
				if len(a.targets) == 0 {
					t.Fatalf("unexpected target pick")
				}
				err = g.ResolvePickTargets(open.ID, open.Chooser, a.targets[0])
				a.targets = a.targets[1:]
			case game.PendingChoiceOwnPermanents:
				if len(a.sacrifice) == 0 {
					t.Fatalf("unexpected own_permanents choice")
				}
				err = g.ResolveOwnPermanents(open.ID, open.Chooser, a.sacrifice[0])
				a.sacrifice = a.sacrifice[1:]
			case game.PendingChoiceConfirm:
				if len(a.confirm) == 0 {
					t.Fatalf("unexpected confirm")
				}
				err = g.ResolveConfirm(open.ID, open.Chooser, a.confirm[0])
				a.confirm = a.confirm[1:]
			case game.PendingChoiceDiscardFromHand:
				if !a.discard {
					t.Fatalf("unexpected discard prompt")
				}
				var pick []uuid.UUID
				for _, p := range g.Seats {
					if p.ID == open.Chooser && len(p.Hand.Cards) > 0 {
						pick = []uuid.UUID{p.Hand.Cards[0].InstanceID}
					}
				}
				err = g.ResolvePendingChoice(open.ID, open.Chooser, pick)
			default:
				t.Fatalf("unexpected %s", open.Kind)
			}
			if err != nil {
				t.Fatalf("answering %s: %v", open.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack did not settle")
}

// f148Cranked cranks `oracle` (a Contraption put on sprocket 1) as the
// precombat main phase begins, answering its target with `target`.
func f148Cranked(t *testing.T, g *game.Game, me *game.Player, name, oracle string, target game.TargetRef) uuid.UUID {
	t.Helper()
	id := c2PushContraption(g, me.ID, name, oracle, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f148Settle(t, g, &f148Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{target}}})
	return id
}

// f148GraveCreature puts a creature card into `owner`'s graveyard.
func f148GraveCreature(g *game.Game, owner *game.Player, name string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		owner.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Test", Power: 1, Toughness: 1, Owner: owner.ID, Controller: owner.ID})
	})
	return id
}

func TestLackeyRecyclerPutsAGraveyardCreatureOnTopOfYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dead := f148GraveCreature(g, me, "Dead Bear")
	f148Cranked(t, g, me, "Lackey Recycler", f148LackeyRecycler, effectstest.FrCard(dead))
	if n := len(me.Library.Cards); n == 0 || me.Library.Cards[n-1].InstanceID != dead {
		t.Fatal("the creature card is not on top of the library")
	}
	for _, c := range me.Graveyard.Cards {
		if c.InstanceID == dead {
			t.Fatal("the creature card is still in the graveyard")
		}
	}
}

func TestMandatoryFriendshipShacklesShrinksTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 3, 3)
	f148Cranked(t, g, me, "Mandatory Friendship Shackles", f148MandatoryFriendshipShackles, effectstest.FrCard(bear))
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 2 || tough != 2 {
		t.Fatalf("Bear is %d/%d, want 2/2", p, tough)
	}
}

// Midlife Upgrade sacrifices X Contraptions as it is cast and assembles X
// plus one; a count that disagrees with X is refused.
func TestMidlifeUpgradeSacrificesXAndAssemblesXPlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 6)
	one := c2PushContraption(g, me.ID, "One", "", 1)
	two := c2PushContraption(g, me.ID, "Two", "", 2)
	if _, err := effectstest.CastWithTapParams(t, g, "Midlife Upgrade", "Sorcery", "{3}{W}", f148MidlifeUpgrade,
		game.CastSpellParams{Strict: true, XValue: 2, SacrificeIDs: []uuid.UUID{one}}); err == nil {
		t.Fatal("one Contraption paid for X = 2")
	}
	before := len(g.Events)
	if _, err := effectstest.CastWithTapParams(t, g, "Midlife Upgrade", "Sorcery", "{3}{W}", f148MidlifeUpgrade,
		game.CastSpellParams{XValue: 2, SacrificeIDs: []uuid.UUID{one, two}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f148Settle(t, g, &f148Answers{options: []int{0, 1, 2}})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 3 {
		t.Fatalf("assembled %d, want X + 1 = 3", len(ids))
	}
	if len(me.ScrapheapCards()) != 2 {
		t.Errorf("the scrapheap holds %d, want the 2 sacrificed", len(me.ScrapheapCards()))
	}
	// X = 0: nothing sacrificed, one assembled.
	before = len(g.Events)
	if _, err := effectstest.CastWithTapParams(t, g, "Midlife Upgrade", "Sorcery", "{3}{W}", f148MidlifeUpgrade, game.CastSpellParams{XValue: 0}); err != nil {
		t.Fatalf("cast X=0: %v", err)
	}
	f148Settle(t, g, &f148Answers{options: []int{0}})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 1 {
		t.Fatalf("X = 0 assembled %d, want 1", len(ids))
	}
}

// Neural Network takes a creature whose power is at most the creature
// cards in its controller's graveyard, untaps it and gives it haste.
func TestNeuralNetworkStealsAnEligibleCreatureForTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	small := effectstest.PushVanillaCreature(g, them.ID, "Small", 2, 2)
	big := effectstest.PushVanillaCreature(g, them.ID, "Big", 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == small {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	f148GraveCreature(g, them, "Dead One")
	f148GraveCreature(g, them, "Dead Two")
	f148GraveCreature(g, me, "Mine")
	id := c2PushContraption(g, me.ID, "Neural Network", f148NeuralNetwork, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f148Settle(t, g, &f148Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{effectstest.FrCard(small)}}})
	c := effectstest.FindBattlefieldCardForTest(g, small)
	if c == nil || c.Controller != me.ID || c.Tapped {
		t.Fatalf("the creature is %+v, want mine and untapped", c)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, small, "haste") {
		t.Error("no haste")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, big); c == nil || c.Controller != them.ID {
		t.Error("the other creature changed hands")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.DiscardIfOwed(t, g)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if c := effectstest.FindBattlefieldCardForTest(g, small); c == nil || c.Controller == me.ID {
		t.Errorf("control did not end with the turn: %+v", c)
	}
}

func TestNeuralNetworkRefusesATargetWithTooMuchPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	big := effectstest.PushVanillaCreature(g, them.ID, "Big", 3, 3)
	f148GraveCreature(g, them, "Dead One")
	id := c2PushContraption(g, me.ID, "Neural Network", f148NeuralNetwork, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	// The crank is answered; the trigger then has no legal target and is
	// put on no stack, so the Big creature is never taken.
	f148Settle(t, g, &f148Answers{cranks: [][]uuid.UUID{{id}}})
	if c := effectstest.FindBattlefieldCardForTest(g, big); c == nil || c.Controller != them.ID {
		t.Fatalf("the creature changed hands: %+v", c)
	}
}

func TestOakenPowerSuitPumpsByTheGreatestPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "Brute", 5, 5)
	effectstest.PushVanillaCreature(g, them.ID, "Theirs", 9, 9)
	f148Cranked(t, g, me, "Oaken Power Suit", f148OakenPowerSuit, effectstest.FrCard(bear))
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 7 || tough != 7 {
		t.Fatalf("Bear is %d/%d, want 7/7", p, tough)
	}
}

func TestOpticalOptimizerMakesAnArtifactThatTapsToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f148Cranked(t, g, me, "Optical Optimizer", f148OpticalOptimizer, effectstest.FrCard(bear))
	if !slices.Contains(effectstest.EffectiveTypes(t, g, bear), "Artifact") {
		t.Fatal("not an artifact")
	}
	hand := len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the granted ability: %v", err)
	}
	f148Settle(t, g, &f148Answers{})
	if len(me.Hand.Cards) != hand+1 {
		t.Fatalf("hand %d, want %d", len(me.Hand.Cards), hand+1)
	}
}

func TestOvertOperativeAssemblesOnCombatDamageToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 3)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	op := effectstest.PushCatalogPermanent(g, me.ID, "Overt Operative", "Creature — Human Ninja Rigger", f148OvertOperative, false)
	if !effectstest.HasKeywordOnBattlefield(t, g, op, "menace") {
		t.Error("no menace")
	}
	before := len(g.Events)
	effectstest.DealCombatDamageToPlayer(g, op, them.ID, 2)
	f148Settle(t, g, &f148Answers{options: []int{0}})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 1 {
		t.Fatalf("assembled %d, want 1", len(ids))
	}
	// Damage to a creature is no trigger.
	before = len(g.Events)
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 1, 1)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: op, Target: foe, Amount: 2, Combat: true})
	})
	f148Settle(t, g, &f148Answers{})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 0 {
		t.Fatalf("assembled %d for damage to a creature", len(ids))
	}
}

func TestPetProjectReanimatesAnOpponentsCreatureUnderYourControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	dead := f148GraveCreature(g, them, "Their Dead")
	f148Cranked(t, g, me, "Pet Project", f148PetProject, effectstest.FrCard(dead))
	if c := effectstest.FindBattlefieldCardForTest(g, dead); c == nil || c.Controller != me.ID || c.Owner != them.ID {
		t.Fatalf("the creature is %+v, want mine on the battlefield, owned by them", c)
	}
}

func TestQuickStickLickTrickPumpsAndGivesLifelink(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f148Cranked(t, g, me, "Quick-Stick Lick Trick", f148QuickStickLickTrick, effectstest.FrCard(bear))
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Fatalf("Bear is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "lifelink") {
		t.Error("no lifelink")
	}
}

// Rapid Prototyper counts the artifacts you control as it resolves, itself
// included, and the token is that size for good.
func TestRapidPrototyperMakesAnXByXConstruct(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pebble", "Artifact", "", false)
	effectstest.PushCatalogPermanent(g, g.Seats[1-g.Turn.ActiveSeat].ID, "Theirs", "Artifact", "", false)
	id := c2PushContraption(g, me.ID, "Rapid Prototyper", f148RapidPrototyper, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f148Settle(t, g, &f148Answers{cranks: [][]uuid.UUID{{id}}})
	var construct uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Construct" && c.Controller == me.ID {
			construct = c.InstanceID
		}
	}
	if construct == uuid.Nil {
		t.Fatal("no Construct token")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, construct); p != 3 || tough != 3 {
		t.Fatalf("the Construct is %d/%d, want 3/3 (the Prototyper and two others)", p, tough)
	}
	types := effectstest.EffectiveTypes(t, g, construct)
	if !slices.Contains(types, "Artifact") || !slices.Contains(types, "Creature") {
		t.Errorf("the Construct is %v, want an artifact creature", types)
	}
}
