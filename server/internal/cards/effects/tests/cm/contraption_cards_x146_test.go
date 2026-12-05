package testscm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_cards_x146_test.go pins the S82 GAP7 f146 cards (#6479, seam
// S7-08): Dogsnail Engine, Dual Doomsuits, Duplication Device, Faerie Aerie,
// Finders, Keepers, First Pick, Garbage Elemental, Genetic Recombinator, Gift
// Horse and Gnomeball Machine.

const (
	f146Dogsnail     = "30919630-a809-48d0-b5b1-edc02d3c36cd"
	f146Doomsuits    = "66141f0f-aea5-4119-8161-ba3b94c65bb4"
	f146Duplication  = "5dee1b7e-7175-481d-9fa1-1873c73ffafc"
	f146FaerieAerie  = "22b92238-4d6a-483d-b916-fbb07c831870"
	f146Finders      = "b78c9f83-5f13-473f-9639-ddb4fd8fe926"
	f146FirstPick    = "5a4859f5-f8ae-4a6b-95a8-94d00f6249de"
	f146GarbageElem  = "bce2c828-ab6a-4508-8454-295b1478d87f"
	f146Recombinator = "b8ed29be-e95d-4ab0-a85a-9b519716aca3"
	f146GiftHorse    = "fb3cb294-597b-48cd-8cae-3422f4cc0233"
	f146Gnomeball    = "c97efd47-9f34-4e0b-b6e2-8fd5ccfb0108"
)

// f146Answers are the scripted answers f146Settle gives, each list in order.
type f146Answers struct {
	options   []int // option picks (sprockets, may questions), by index
	cranks    [][]uuid.UUID
	targets   [][]game.TargetRef
	sacrifice [][]uuid.UUID // own_permanents picks; nil declines
	confirm   []bool
	discard   bool // answer a discard prompt with the first card
}

// f146Settle answers the open questions from `a` and passes priority until
// the stack is empty. A question it has no answer for fails the test.
func f146Settle(t *testing.T, g *game.Game, a *f146Answers) {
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

// f146Cranked cranks `oracle` (a Contraption put on sprocket 1) as the
// precombat main phase begins, answering its target with `target`.
func f146Cranked(t *testing.T, g *game.Game, me *game.Player, name, oracle string, target game.TargetRef) uuid.UUID {
	t.Helper()
	id := c2PushContraption(g, me.ID, name, oracle, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{target}}})
	return id
}

func f146Player(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetPlayer, ID: id} }

// f146Count is how many permanents `owner` controls named `name`.
func f146Count(g *game.Game, owner uuid.UUID, name string) int {
	return effectstest.CountBattlefieldNamed(g, owner, name)
}

func TestDogsnailEngineGainsLifeEqualToTheGreatestPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushVanillaCreature(g, me.ID, "Small", 2, 2)
	effectstest.PushVanillaCreature(g, me.ID, "Big", 5, 5)
	effectstest.PushVanillaCreature(g, g.Seats[1-g.Turn.ActiveSeat].ID, "Theirs", 9, 9)
	life := me.Life
	f146Cranked(t, g, me, "Dogsnail Engine", f146Dogsnail, f146Player(me.ID))
	if me.Life != life+5 {
		t.Fatalf("life %d, want %d", me.Life, life+5)
	}
}

func TestDualDoomsuitsDoublesDamageFromYourSourcesThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, them.ID, "Theirs", 2, 2)
	hit := func(src uuid.UUID) int {
		life := me.Life
		g.WithWriteLock(func() {
			if err := g.DealDamageToPlayerForEffect(src, me.ID, 3); err != nil {
				t.Fatal(err)
			}
		})
		return life - me.Life
	}
	if got := hit(mine); got != 3 {
		t.Fatalf("before the crank a source dealt %d, want 3", got)
	}
	id := c2PushContraption(g, me.ID, "Dual Doomsuits", f146Doomsuits, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{cranks: [][]uuid.UUID{{id}}})
	if got := hit(mine); got != 6 {
		t.Errorf("my source dealt %d after the crank, want 6", got)
	}
	if got := hit(theirs); got != 3 {
		t.Errorf("their source dealt %d after the crank, want 3", got)
	}
}

func TestDuplicationDeviceMakesTheTargetAnArtifactCopyOfAnyCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	giant := effectstest.PushVanillaCreature(g, them.ID, "Giant", 6, 7)
	id := c2PushContraption(g, me.ID, "Duplication Device", f146Duplication, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{
		cranks:    [][]uuid.UUID{{id}},
		targets:   [][]game.TargetRef{{effectstest.FrCard(bear)}},
		sacrifice: [][]uuid.UUID{{giant}},
	})
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 6 || tough != 7 {
		t.Fatalf("the target is %d/%d, want the Giant's 6/7", p, tough)
	}
	if !slices.Contains(effectstest.EffectiveTypes(t, g, bear), "Artifact") {
		t.Error("the copy is not an artifact")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, giant); c == nil || c.Controller != them.ID {
		t.Error("the model changed")
	}
}

func TestFaerieAerieMakesTwoSpiesExiledAtTheNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	id := c2PushContraption(g, me.ID, "Faerie Aerie", f146FaerieAerie, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{cranks: [][]uuid.UUID{{id}}})
	if n := f146Count(g, me.ID, "Faerie Spy"); n != 2 {
		t.Fatalf("%d Faerie Spies, want 2", n)
	}
	var spy uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Faerie Spy" {
			spy = c.InstanceID
		}
	}
	if p, tough := effectstest.EffectivePTOf(t, g, spy); p != 1 || tough != 1 {
		t.Errorf("Faerie Spy is %d/%d", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, spy, "flying") || !effectstest.HasKeywordOnBattlefield(t, g, spy, "haste") {
		t.Error("the Faerie Spy lacks flying or haste")
	}
	hand := len(me.Hand.Cards)
	effectstest.DealCombatDamageToPlayer(g, spy, them.ID, 1)
	f146Settle(t, g, &f146Answers{})
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d, want %d: the Faerie Spy's trigger did not draw", len(me.Hand.Cards), hand+1)
	}
	effectstest.AdvanceToEndStep(t, g)
	f146Settle(t, g, &f146Answers{})
	if n := f146Count(g, me.ID, "Faerie Spy"); n != 0 {
		t.Fatalf("%d Faerie Spies left after the end step, want 0", n)
	}
}

func TestFindersKeepersDestroysACreatureThenAssembles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 2)
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Finders, Keepers", "Sorcery", f146Finders, effectstest.CardTargets(foe))
	f146Settle(t, g, &f146Answers{options: []int{1}})
	if effectstest.FindBattlefieldCardForTest(g, foe) != nil {
		t.Fatal("the creature survived")
	}
	if ids, s := c2Assembled(g, me.ID, before); len(ids) != 1 || s[0] != 2 {
		t.Fatalf("assembled %v on %v, want one on sprocket 2", ids, s)
	}
}

func TestFirstPickDestroysAnArtifactOrEnchantmentThenAssembles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 2)
	rock := effectstest.PushCatalogPermanent(g, them.ID, "Rock", "Artifact", "", false)
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	hand := game.Card{InstanceID: uuid.New(), Name: "First Pick", TypeLine: "Instant", OracleID: f146FirstPick, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(hand)
	effectstest.B06AddMana(me, "G", "C", "C", "C")
	if err := g.CastSpell(me.ID, hand.InstanceID, game.CastSpellParams{Strict: true, Targets: effectstest.CardTargets(foe)}); err == nil {
		t.Fatal("targeted a plain creature")
	}
	before := len(g.Events)
	if err := g.CastSpell(me.ID, hand.InstanceID, game.CastSpellParams{Strict: true, Targets: effectstest.CardTargets(rock)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f146Settle(t, g, &f146Answers{options: []int{0}})
	if effectstest.FindBattlefieldCardForTest(g, rock) != nil {
		t.Fatal("the artifact survived")
	}
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 1 {
		t.Fatalf("assembled %d, want 1", len(ids))
	}
}

func TestGarbageElementalAssemblesWhenItEntersAndHasUndying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := len(g.Events)
	el := effectstest.CastAndResolveCreature(t, g, "Garbage Elemental", "Creature — Elemental Rigger", f146GarbageElem)
	f146Settle(t, g, &f146Answers{options: []int{2}})
	if ids, s := c2Assembled(g, me.ID, before); len(ids) != 1 || s[0] != 3 {
		t.Fatalf("assembled %v on %v, want one on sprocket 3", ids, s)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, el, "undying") {
		t.Error("no undying")
	}
}

func TestGeneticRecombinatorPumpsUpToTwoCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 3, 3)
	c := effectstest.PushVanillaCreature(g, me.ID, "C", 1, 1)
	id := c2PushContraption(g, me.ID, "Genetic Recombinator", f146Recombinator, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{effectstest.FrCard(a), effectstest.FrCard(b)}}})
	for id, want := range map[uuid.UUID]int{a: 4, b: 5, c: 1} {
		if p, tough := effectstest.EffectivePTOf(t, g, id); p != want || tough != want {
			t.Errorf("%v is %d/%d, want %d/%d", id, p, tough, want, want)
		}
	}
}

func TestGiftHorseMakesGoblinsEqualToTheDifference(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	before := len(g.Events)
	id := c2PushContraption(g, me.ID, "Gift Horse", f146GiftHorse, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{cranks: [][]uuid.UUID{{id}}})
	var rolls []int
	for _, ev := range g.Events[before:] {
		if ev.Kind == game.EventRollDie {
			rolls = append(rolls, ev.Amount)
		}
	}
	if len(rolls) != 2 {
		t.Fatalf("rolled %v, want two dice", rolls)
	}
	want := max(rolls[0], rolls[1]) - min(rolls[0], rolls[1])
	if got := f146Count(g, me.ID, "Goblin"); got != want {
		t.Fatalf("%d Goblins for rolls %v, want %d", got, rolls, want)
	}
}

func TestGnomeballMachineMakesTwoGnomes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := c2PushContraption(g, me.ID, "Gnomeball Machine", f146Gnomeball, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f146Settle(t, g, &f146Answers{cranks: [][]uuid.UUID{{id}}})
	if n := f146Count(g, me.ID, "Gnome"); n != 2 {
		t.Fatalf("%d Gnomes, want 2", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Gnome" && !slices.Contains(effectstest.EffectiveTypes(t, g, c.InstanceID), "Artifact") {
			t.Error("a Gnome is not an artifact")
		}
	}
}
