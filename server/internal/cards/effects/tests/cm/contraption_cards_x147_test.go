package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_cards_x147_test.go pins the S82 GAP7 f147 cards (#6479, seam
// S7-08): Goblin Slingshot, Guest List, Hard Hat Area, Head Banger, Hypnotic
// Swirly Disc, Inflation Station, Insufferable Syphon, Jamming Device,
// Joyride Rigger and Kindly Cognician.

const (
	f147GoblinSlingshot    = "506e4511-2982-40d7-948d-4b3a7fb68640"
	f147GuestList          = "78b96bf9-ef68-4bdc-baf0-0f21ec973b35"
	f147HardHatArea        = "7802dd26-b9fe-4b5f-bcab-f46ca92f64c9"
	f147HeadBanger         = "f346a4d9-28fe-4fbb-85e1-567e787f84fc"
	f147HypnoticSwirlyDisc = "90dedce1-087c-44c5-b62c-cbf1ecf92cfa"
	f147InflationStation   = "6793afc6-33da-45cd-a607-45ef0f98a778"
	f147InsufferableSyphon = "a60315c7-4445-47a0-9261-06f709dc3fe3"
	f147JammingDevice      = "2426a8f9-2864-47a0-8004-0adb9eb4c4d6"
	f147JoyrideRigger      = "c3ed29c2-2d39-4397-855f-e9a3a40b3e07"
	f147KindlyCognician    = "6c9dd5f8-5dfe-49a6-a522-9acf2a73c227"
)

// f147Answers are the scripted answers f147Settle gives, each list in order.
type f147Answers struct {
	options   []int // option picks (sprockets, may questions), by index
	cranks    [][]uuid.UUID
	targets   [][]game.TargetRef
	sacrifice [][]uuid.UUID // own_permanents picks; nil declines
	confirm   []bool
	discard   bool // answer a discard prompt with the first card
}

// f147Settle answers the open questions from `a` and passes priority until
// the stack is empty. A question it has no answer for fails the test.
func f147Settle(t *testing.T, g *game.Game, a *f147Answers) {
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

// f147Cranked cranks `oracle` (a Contraption put on sprocket 1) as the
// precombat main phase begins, answering its target with `target`.
func f147Cranked(t *testing.T, g *game.Game, me *game.Player, name, oracle string, target game.TargetRef) uuid.UUID {
	t.Helper()
	id := c2PushContraption(g, me.ID, name, oracle, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f147Settle(t, g, &f147Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{target}}})
	return id
}

func f147Player(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetPlayer, ID: id} }

func TestGoblinSlingshotPumpsYourCreaturesAndGivesTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 1, 1)
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 2, 2)
	id := c2PushContraption(g, me.ID, "Goblin Slingshot", f147GoblinSlingshot, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f147Settle(t, g, &f147Answers{cranks: [][]uuid.UUID{{id}}})
	for creature, want := range map[uuid.UUID]int{a: 4, b: 3, foe: 2} {
		if p, _ := effectstest.EffectivePTOf(t, g, creature); p != want {
			t.Errorf("%v has power %d, want %d", creature, p, want)
		}
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, a, "trample") || !effectstest.HasKeywordOnBattlefield(t, g, b, "trample") {
		t.Error("my creatures lack trample")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, foe, "trample") {
		t.Error("their creature has trample")
	}
}

func TestGuestListShrinksByTheCreatureCardsInItsControllersGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	foe := effectstest.PushVanillaCreature(g, them.ID, "Foe", 4, 4)
	for _, c := range []game.Card{
		{Name: "Dead One", TypeLine: "Creature — Test"}, {Name: "Dead Two", TypeLine: "Creature — Test"}, {Name: "Spell", TypeLine: "Sorcery"},
	} {
		c.InstanceID, c.Owner, c.Controller = uuid.New(), them.ID, them.ID
		them.Graveyard.PushTop(c)
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mine", TypeLine: "Creature — Test", Owner: me.ID, Controller: me.ID})
	f147Cranked(t, g, me, "Guest List", f147GuestList, effectstest.FrCard(foe))
	if p, tough := effectstest.EffectivePTOf(t, g, foe); p != 2 || tough != 2 {
		t.Fatalf("the target is %d/%d, want 2/2", p, tough)
	}
}

func TestHardHatAreaAssemblesTheDifferenceOfTwoDice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 8)
	id := c2PushContraption(g, me.ID, "Hard Hat Area", f147HardHatArea, 1)
	before := len(g.Events)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f147Settle(t, g, &f147Answers{cranks: [][]uuid.UUID{{id}}, options: []int{0, 0, 0, 0, 0}})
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
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != want {
		t.Fatalf("assembled %d for rolls %v, want %d", len(ids), rolls, want)
	}
}

func TestHeadBangerMakesTheTargetMustBeBlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f147Cranked(t, g, me, "Head Banger", f147HeadBanger, effectstest.FrCard(bear))
	found := false
	for _, e := range g.ScopedEffects {
		for _, m := range e.Mods {
			if m.Kind == game.ModAddBlockRequirement && m.Text == string(game.BlockRequirementMustBeBlocked) {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no must-be-blocked requirement was recorded")
	}
}

func TestHypnoticSwirlyDiscMillsForEachCreatureYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	effectstest.PushVanillaCreature(g, me.ID, "A", 1, 1)
	effectstest.PushVanillaCreature(g, me.ID, "B", 1, 1)
	effectstest.PushVanillaCreature(g, them.ID, "Theirs", 1, 1)
	lib := len(them.Library.Cards)
	f147Cranked(t, g, me, "Hypnotic Swirly Disc", f147HypnoticSwirlyDisc, f147Player(them.ID))
	if got := lib - len(them.Library.Cards); got != 2 {
		t.Fatalf("milled %d, want 2", got)
	}
}

func TestInflationStationPumpsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f147Cranked(t, g, me, "Inflation Station", f147InflationStation, effectstest.FrCard(bear))
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 5 || tough != 5 {
		t.Fatalf("Bear is %d/%d, want 5/5", p, tough)
	}
}

func TestInsufferableSyphonMakesAPlayerDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	for _, n := range []string{"One", "Two"} {
		them.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: n, TypeLine: "Sorcery", Owner: them.ID, Controller: them.ID})
	}
	hand, yard := len(them.Hand.Cards), len(them.Graveyard.Cards)
	id := c2PushContraption(g, me.ID, "Insufferable Syphon", f147InsufferableSyphon, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f147Settle(t, g, &f147Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{f147Player(them.ID)}}, discard: true})
	if len(them.Hand.Cards) != hand-1 || len(them.Graveyard.Cards) != yard+1 {
		t.Fatalf("hand %d graveyard %d, want %d and %d", len(them.Hand.Cards), len(them.Graveyard.Cards), hand-1, yard+1)
	}
}

func TestJammingDeviceShrinksOnlyTheTargetPlayersCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	a := effectstest.PushVanillaCreature(g, them.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, them.ID, "B", 3, 3)
	id := c2PushContraption(g, me.ID, "Jamming Device", f147JammingDevice, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	f147Settle(t, g, &f147Answers{cranks: [][]uuid.UUID{{id}}, targets: [][]game.TargetRef{{f147Player(them.ID)}}})
	for creature, want := range map[uuid.UUID]int{mine: 2, a: 1, b: 2} {
		if p, _ := effectstest.EffectivePTOf(t, g, creature); p != want {
			t.Errorf("%v has power %d, want %d", creature, p, want)
		}
	}
}

func TestJoyrideRiggerAssemblesWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := len(g.Events)
	effectstest.CastAndResolveCreature(t, g, "Joyride Rigger", "Creature — Goblin Rigger", f147JoyrideRigger)
	f147Settle(t, g, &f147Answers{options: []int{1}})
	if ids, s := c2Assembled(g, me.ID, before); len(ids) != 1 || s[0] != 2 {
		t.Fatalf("assembled %v on %v, want one on sprocket 2", ids, s)
	}
}

// Kindly Cognician discounts a spell whose printed text refers to artifacts
// or Contraptions by {1}, and no other.
func TestKindlyCognicianDiscountsSpellsThatReferToArtifacts(t *testing.T) {
	for _, tc := range []struct {
		fact game.PrintedFact
		pay  []string
		ok   bool
	}{
		{game.PrintedYes, []string{"R", "C"}, true},
		{game.PrintedNo, []string{"R", "C"}, false},
		{game.PrintedUnknown, []string{"R", "C"}, false},
		{game.PrintedNo, []string{"R", "C", "C"}, true},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		effectstest.PushCatalogPermanent(g, me.ID, "Kindly Cognician", "Artifact Creature — Cyborg Artificer", f147KindlyCognician, false)
		spell := game.Card{
			InstanceID: uuid.New(), Name: "Shatter Alike", TypeLine: "Sorcery", ManaCost: "{2}{R}",
			ArtifactTextRef: tc.fact, Owner: me.ID, Controller: me.ID,
		}
		me.Hand.PushTop(spell)
		effectstest.B06AddMana(me, tc.pay...)
		err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{Strict: true})
		if (err == nil) != tc.ok {
			t.Errorf("fact %v paying %v: err %v, want ok=%v", tc.fact, tc.pay, err, tc.ok)
		}
	}
}
