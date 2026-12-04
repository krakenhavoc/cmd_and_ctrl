package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_f150_cards_test.go pins the S82 GAP7 f150 Unstable cards
// (#6479, seam S7-08, plus reassemble: game/contraptions_reassemble.go).

const (
	f150Nanny   = "2be2b936-3899-4932-940e-7ec989607ec8"
	f150Rocket  = "4d98a9ba-dcdc-471d-99dd-d21ef751c1f5"
	f150Thud    = "47ae3ff3-9f10-4901-97c3-d1bb090382ab"
	f150Tunnel  = "ddafd669-3aab-4223-b04a-85ac1519988b"
	f150Tread   = "bc77365f-bab0-4e20-9a3d-5ef067fc4c66"
	f150Hammer  = "0dcc0317-bab6-4600-a7bc-2c190394fbcc"
	f150Twiddle = "a65fb7e7-a338-4006-877e-2efdecc125a7"
	f150Command = "5d0fd8ee-2cc1-4ed8-9395-1660d15cc9f3"
	f150Widget  = "ae6fb3d8-0da3-4d4d-b7d6-131866e8ed0f"
	f150Double  = "04bf6999-0d88-4a27-ad69-f3c4e08adc09"
)

// f150Answers drives the open questions: sprockets always take the first,
// a pay_unless takes `pay`, and `choose` / `target` answer the rest.
type f150Answers struct {
	pay    bool
	choose func(open *game.PendingChoice) []uuid.UUID
	target uuid.UUID
}

func f150Settle(t *testing.T, g *game.Game, a f150Answers) {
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
				err = g.ResolveOptionPick(open.ID, open.Chooser, 0)
			case game.PendingChoiceChooseCards:
				if a.choose == nil {
					t.Fatalf("unexpected choose_cards %v", open.ChooseCards)
				}
				err = g.ResolveChooseCards(open.ID, open.Chooser, a.choose(open))
			case game.PendingChoiceOwnPermanents:
				err = g.ResolveOwnPermanents(open.ID, open.Chooser, a.choose(open))
			case game.PendingChoiceConfirm:
				err = g.ResolveConfirm(open.ID, open.Chooser, true)
			case game.PendingChoicePayUnless:
				err = g.ResolvePayUnless(open.ID, open.Chooser, a.pay)
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTargets(open.ID, open.Chooser, []game.TargetRef{effectstest.FrCard(a.target)})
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

// f150Crank puts the Contraption on sprocket 1, walks to the precombat main
// phase and cranks it. `rest` answers every choose_cards after the crank's
// own.
func f150Crank(t *testing.T, g *game.Game, me *game.Player, name, oracle string, a f150Answers) uuid.UUID {
	t.Helper()
	id := c2PushContraption(g, me.ID, name, oracle, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	inner := a.choose
	a.choose = func(open *game.PendingChoice) []uuid.UUID {
		for _, c := range open.ChooseCards {
			if c == id {
				return []uuid.UUID{id}
			}
		}
		if inner == nil {
			t.Fatalf("unexpected choose_cards %v", open.ChooseCards)
		}
		return inner(open)
	}
	f150Settle(t, g, a)
	return id
}

func TestF150CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f150Nanny: "Suspicious Nanny", f150Rocket: "Targeting Rocket", f150Thud: "Thud-for-Duds",
		f150Tunnel: "Top-Secret Tunnel", f150Tread: "Tread Mill", f150Hammer: "Turbo-Thwacking Auto-Hammer",
		f150Twiddle: "Twiddlestick Charger", f150Command: "Very Cryptic Command", f150Widget: "Widget Contraption",
		f150Double: "Work a Double",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func TestF150TreadMillPumpsAndGrantsVigilance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f150Crank(t, g, me, "Tread Mill", f150Tread, f150Answers{target: bear})
	if p, tough := c2PT(t, g, bear); p != 3 || tough != 4 {
		t.Fatalf("Bear is %d/%d, want 3/4", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "vigilance") || !c2IsArtifact(t, g, bear) {
		t.Error("no vigilance or not an artifact")
	}
}

func TestF150HammerGrantsDoubleStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f150Crank(t, g, me, "Turbo-Thwacking Auto-Hammer", f150Hammer, f150Answers{target: bear})
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "double strike") {
		t.Fatal("no double strike")
	}
}

func TestF150TunnelMakesTheTargetUnblockable(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	other := effectstest.PushVanillaCreature(g, me.ID, "Other", 2, 2)
	f150Crank(t, g, me, "Top-Secret Tunnel", f150Tunnel, f150Answers{target: mine})
	effectstest.AssertRestrictions(t, g, mine, game.CantBeBlocked)
	if effectstest.AuraRestrictions(t, g, other)&game.CantBeBlocked != 0 {
		t.Error("another creature can't be blocked")
	}
}

func TestF150RocketRequiresTheTargetToBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 2, 2)
	f150Crank(t, g, me, "Targeting Rocket", f150Rocket, f150Answers{target: foe})
	if reqs := effectstest.LayeredCard(t, g, foe).Effective().BlockRequirements; len(reqs) != 1 || reqs[0].Kind != game.BlockRequirementBlocks {
		t.Fatalf("block requirements %+v, want one blocks", reqs)
	}
}

func TestF150TwiddlestickTapsTheTargetOnTheFirstChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	f150Crank(t, g, me, "Twiddlestick Charger", f150Twiddle, f150Answers{target: bear})
	if c := effectstest.FindBattlefieldCardForTest(g, bear); c == nil || !c.Tapped {
		t.Fatal("the creature was not tapped by the first option")
	}
}

func TestF150WidgetAssemblesWhenCranked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	deck := c2GiveDeck(g, me, 3)
	before := len(g.Events)
	f150Crank(t, g, me, "Widget Contraption", f150Widget, f150Answers{})
	ids, _ := c2Assembled(g, me.ID, before)
	if len(ids) != 1 || ids[0] != deck[2].InstanceID {
		t.Fatalf("assembled %v, want the top Contraption", ids)
	}
}

func TestF150WorkADoubleAssemblesTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	deck := c2GiveDeck(g, me, 4)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Work a Double", "Sorcery", f150Double, nil)
	f150Settle(t, g, f150Answers{})
	ids, _ := c2Assembled(g, me.ID, before)
	if len(ids) != 2 || ids[0] != deck[3].InstanceID || ids[1] != deck[2].InstanceID {
		t.Fatalf("assembled %v, want the top two", ids)
	}
}

func TestF150ThudDealsTheDifference(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	big := effectstest.PushVanillaCreature(g, me.ID, "Big", 1, 20)
	f150Crank(t, g, me, "Thud-for-Duds", f150Thud, f150Answers{target: big})
	var rolls []int
	for _, ev := range g.Events {
		if ev.Kind == game.EventRollDie {
			rolls = append(rolls, ev.Amount)
		}
	}
	c := effectstest.FindBattlefieldCardForTest(g, big)
	if c == nil {
		t.Fatal("Big died")
	}
	if len(rolls) >= 2 {
		a, b := rolls[len(rolls)-2], rolls[len(rolls)-1]
		want := max(a-b, b-a)
		if effectstest.DamageMarkedOn(g, big) != want {
			t.Fatalf("rolled %d and %d: damage %d, want %d", a, b, effectstest.DamageMarkedOn(g, big), want)
		}
	} else if effectstest.DamageMarkedOn(g, big) > 5 {
		t.Fatalf("damage %d exceeds the largest difference", effectstest.DamageMarkedOn(g, big))
	}
}

func TestF150NannyReassemblesAContraptionOntoYourSprocket(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	theirs := c2PushContraption(g, opp.ID, "Arms Depot", c2ArmsDepot, 2)
	g.WithWriteLock(func() {
		if err := g.ReassembleContraptionForEffect(me.ID, uuid.Nil, theirs); err != nil {
			t.Fatal(err)
		}
	})
	c2Settle(t, g, &c2Answers{sprockets: []int{3}})
	c := effectstest.FindBattlefieldCardForTest(g, theirs)
	if c == nil || c.Controller != me.ID || c.Sprocket != 3 {
		t.Fatalf("not reassembled onto sprocket 3: %+v", c)
	}
	// A creature is not a Contraption: nothing is asked.
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.ReassembleContraptionForEffect(me.ID, uuid.Nil, bear) })
	c2Settle(t, g, &c2Answers{})
	if b := effectstest.FindBattlefieldCardForTest(g, bear); b == nil || b.Controller != opp.ID {
		t.Fatal("a non-Contraption changed hands")
	}
}

func TestF150VeryCrypticCommandAssemblesAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	deck := c2GiveDeck(g, me, 3)
	effectstest.PushLibraryTyped(me, "Card", "Creature — Bear")
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	hand := me.Hand.Size()
	before := len(g.Events)
	effectstest.CastCatalogSpellWithModes(t, g, "Very Cryptic Command", "Instant", f150Command, []int{2, 3})
	f150Settle(t, g, f150Answers{})
	ids, _ := c2Assembled(g, me.ID, before)
	if len(ids) != 1 || ids[0] != deck[2].InstanceID {
		t.Fatalf("assembled %v", ids)
	}
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d, want %d (one draw, no Wayne England art)", me.Hand.Size(), hand+1)
	}
}

// Suspicious Nanny: combat damage to a player reassembles one of that
// player's Contraptions, never the damaged player's creature.
func TestF150NannyTriggersOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	nanny := effectstest.PushCatalogPermanent(g, me.ID, "Suspicious Nanny", "Creature — Human Spy Rigger", f150Nanny, false)
	theirs := c2PushContraption(g, opp.ID, "Arms Depot", c2ArmsDepot, 2)
	effectstest.DeclareAttack(t, g, opp.ID, nanny)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	f150Settle(t, g, f150Answers{target: theirs})
	c := effectstest.FindBattlefieldCardForTest(g, theirs)
	if c == nil || c.Controller != me.ID || c.Sprocket != 1 {
		t.Fatalf("not reassembled onto the first sprocket (controller %v, sprocket %v)", c != nil && c.Controller == me.ID, c != nil && c.Sprocket == 1)
	}
}

// A card drawn by Wayne England offers the reveal and, taken, draws
// another; one by anyone else asks nothing (the test above).
func TestF150VeryCrypticCommandWayneEnglandDrawsAnother(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 2)
	effectstest.PushLibraryTyped(me, "Card", "Creature — Bear")
	art := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: art, Name: "Wayne's Card", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID,
			Printed: &game.PrintedFacts{Artist: "Wayne England"}})
	})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpellWithModes(t, g, "Very Cryptic Command", "Instant", f150Command, []int{2, 3})
	f150Settle(t, g, f150Answers{})
	if !me.Hand.Contains(art) || me.Hand.Size() != hand+2 {
		t.Fatalf("hand %d (has the Wayne England card: %v), want %d", me.Hand.Size(), me.Hand.Contains(art), hand+2)
	}
}
