package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_f149_cards_test.go pins the S82 GAP7 f149 Unstable cards
// (#6479, seam S7-08): Contraptions and Riggers, each driven through the
// engine's assemble, crank and scrapheap (game/contraptions.go).

const (
	f149RecordStore  = "a8b7ed04-5764-4790-9cc9-faf160cddd67"
	f149Refib        = "1334adab-9beb-486d-96b5-bb63448117f8"
	f149Riveting     = "a6d33c18-c217-4b35-b12d-0f8be1a04e9a"
	f149SapSucker    = "bc298113-393f-4bc4-acfc-ce1109d21305"
	f149SpellSuck    = "89e0fea2-2777-4533-85d8-6a88a1db2512"
	f149Mook         = "4928262c-96eb-475f-ae91-2db82f749cd0"
	f149ServiceRep   = "97644280-f612-4918-b076-69a20f0a9f3b"
	f149Temp         = "92e34cfd-d27a-4352-9451-95ddfa3976dd"
	f149Steamfloggry = "0c2ba70e-6bc9-4df6-8be1-ea0ebf52289c"
	f149Fork         = "fe8a5a54-ff20-4061-8c58-a42ac1acade7"
)

func TestF149CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f149RecordStore: "Record Store", f149Refib: "Refibrillator", f149Riveting: "Riveting Rigger",
		f149SapSucker: "Sap Sucker", f149SpellSuck: "Spell Suck", f149Mook: "Steady-Handed Mook",
		f149ServiceRep: "Steamflogger Service Rep", f149Temp: "Steamflogger Temp", f149Steamfloggry: "Steamfloggery",
		f149Fork: "Sundering Fork",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

// f149Answers drives the open questions: sprockets always take the first,
// a pay_unless takes `pay`, and `choose` / `target` answer the rest.
type f149Answers struct {
	pay    bool
	choose func(open *game.PendingChoice) []uuid.UUID
	target uuid.UUID
}

func f149Settle(t *testing.T, g *game.Game, a f149Answers) {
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

// f149Crank puts the Contraption on sprocket 1, walks to the precombat main
// phase and cranks it. `rest` answers every choose_cards after the crank's
// own.
func f149Crank(t *testing.T, g *game.Game, me *game.Player, name, oracle string, a f149Answers) uuid.UUID {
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
	f149Settle(t, g, a)
	return id
}

func TestF149RecordStoreLooksAtXAndTakesOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var lib []uuid.UUID
	for i := 0; i < 5; i++ {
		lib = append(lib, effectstest.PushLibraryTyped(me, "Card", "Creature — Bear"))
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Ornament", "Artifact", "", false)
	top := make([]uuid.UUID, 0, 2)
	for _, c := range me.Library.Cards[len(me.Library.Cards)-2:] {
		top = append(top, c.InstanceID)
	}
	hand := me.Hand.Size()
	size := len(me.Library.Cards)
	f149Crank(t, g, me, "Record Store", f149RecordStore, f149Answers{choose: func(open *game.PendingChoice) []uuid.UUID {
		// X is two: this Contraption and the Ornament.
		if len(open.ChooseCards) != 2 {
			t.Errorf("looked at %d cards, want 2", len(open.ChooseCards))
		}
		return open.ChooseCards[:1]
	}})
	_ = lib
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	if len(me.Library.Cards) != size-1 {
		t.Fatalf("library %d, want %d", len(me.Library.Cards), size-1)
	}
	inHand := 0
	for _, id := range top {
		if me.Hand.Contains(id) {
			inHand++
		}
	}
	if inHand != 1 {
		t.Errorf("%d of the top two cards are in hand, want 1", inHand)
	}
	// The other of the top two is on the bottom of the library.
	for _, id := range top {
		if !me.Hand.Contains(id) {
			if me.Library.Cards[0].InstanceID != id && me.Library.Cards[1].InstanceID != id {
				t.Errorf("the card not taken is not at the library's bottom")
			}
		}
	}
}

func TestF149RefibrillatorReturnsACreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	spell := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: spell, Name: "Bolt", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	f149Crank(t, g, me, "Refibrillator", f149Refib, f149Answers{target: bear})
	if !me.Hand.Contains(bear) || me.Graveyard.Contains(bear) {
		t.Fatal("the creature card did not return to hand")
	}
	if !me.Graveyard.Contains(spell) {
		t.Error("the instant left the graveyard")
	}
}

func TestF149SapSuckerKeepsItsManaThroughTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	f149Crank(t, g, me, "Sap Sucker", f149SapSucker, f149Answers{})
	effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	effectstest.MkAdvance(t, g)
	effectstest.MkWantPool(t, me, map[string]int{"G": 1})
}

func TestF149SunderingForkDestroysAnyArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	rock := effectstest.PushCatalogPermanent(g, opp.ID, "Rock", "Artifact", "", false)
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	f149Crank(t, g, me, "Sundering Fork", f149Fork, f149Answers{target: rock})
	if effectstest.FindBattlefieldCardForTest(g, rock) != nil {
		t.Fatal("the artifact survived")
	}
	if effectstest.FindBattlefieldCardForTest(g, bear) == nil {
		t.Error("a non-artifact died")
	}
}

func TestF149SpellSuckCountersThenAssembles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	deck := c2GiveDeck(g, me, 3)
	bolt := effectstest.Batch01OpponentCasts(t, g, opp, "Lightning Bolt", effectstest.LightningBoltOracle, "", effectstest.B16TargetPlayer(me.ID))
	before := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Spell Suck", "Instant", f149SpellSuck, effectstest.CardRefs(bolt))
	f149Settle(t, g, f149Answers{})
	if me.Life != 40 {
		t.Fatalf("the Bolt resolved: life %d", me.Life)
	}
	ids, _ := c2Assembled(g, me.ID, before)
	if len(ids) != 1 || ids[0] != deck[2].InstanceID {
		t.Fatalf("assembled %v, want the top Contraption", ids)
	}
}

func TestF149RiggersAssembleOnEntering(t *testing.T) {
	for _, boss := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		c2GiveDeck(g, me, 4)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		if boss {
			effectstest.PushCatalogPermanent(g, me.ID, "Steamflogger Boss", "Creature — Goblin Rigger", c2SteamfloggerBoss, false)
		}
		before := len(g.Events)
		effectstest.CastAndResolveCreature(t, g, "Steady-Handed Mook", "Creature — Human Rigger", f149Mook)
		f149Settle(t, g, f149Answers{})
		want := 1
		if boss {
			want = 2
		}
		if ids, _ := c2Assembled(g, me.ID, before); len(ids) != want {
			t.Fatalf("boss %v: assembled %d, want %d", boss, len(ids), want)
		}
	}
}

func TestF149ServiceRepAssemblesForAGoblinAndOnePaidMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 3)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanent(g, me.ID, "Steamflogger Service Rep", "Creature — Goblin Rigger", f149ServiceRep, false)
	for _, pay := range []bool{false, true} {
		effectstest.B06AddMana(me, "C")
		before := len(g.Events)
		effectstest.CastAndResolveCreature(t, g, "Goblin Guide", "Creature — Goblin Scout", "")
		f149Settle(t, g, f149Answers{pay: pay})
		ids, _ := c2Assembled(g, me.ID, before)
		if pay && len(ids) != 1 || !pay && len(ids) != 0 {
			t.Fatalf("pay %v: assembled %d", pay, len(ids))
		}
	}
	before := len(g.Events)
	effectstest.CastAndResolveCreature(t, g, "Bear", "Creature — Bear", "")
	f149Settle(t, g, f149Answers{pay: true})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 0 {
		t.Fatalf("a non-Goblin assembled %d", len(ids))
	}
}

func TestF149TempAssemblesForSixAndATap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 3)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	temp := effectstest.PushCatalogPermanent(g, me.ID, "Steamflogger Temp", "Creature — Goblin Rigger", f149Temp, false)
	if err := g.ActivateCatalogAbility(me.ID, temp, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated without the mana")
	}
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C", "C")
	before := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, temp, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	f149Settle(t, g, f149Answers{})
	if ids, _ := c2Assembled(g, me.ID, before); len(ids) != 1 {
		t.Fatalf("assembled %d, want 1", len(ids))
	}
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, temp, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated while tapped")
	}
}

func TestF149SteamfloggeryAssemblesTheRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	c2GiveDeck(g, me, 8)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	before := len(g.Events)
	effectstest.CastCatalogSpell(t, g, "Steamfloggery", "Instant", f149Steamfloggry, nil)
	f149Settle(t, g, f149Answers{})
	var roll int
	for _, ev := range g.Events[before:] {
		if ev.Kind == game.EventRollDie && ev.Amount > 0 {
			roll = ev.Amount
		}
	}
	ids, _ := c2Assembled(g, me.ID, before)
	if len(ids) < 1 || len(ids) > 6 || (roll != 0 && len(ids) != roll) {
		t.Fatalf("rolled %d, assembled %d", roll, len(ids))
	}
}

func TestF149RivetingRiggerSacrificesAnArtifactForCountersAndAContraption(t *testing.T) {
	for _, sacrifice := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		c2GiveDeck(g, me, 3)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
		before := len(g.Events)
		rigger := effectstest.CastAndResolveCreature(t, g, "Riveting Rigger", "Artifact Creature — Cyborg Rigger", f149Riveting)
		f149Settle(t, g, f149Answers{choose: func(open *game.PendingChoice) []uuid.UUID {
			if !sacrifice {
				return nil
			}
			return []uuid.UUID{rock}
		}})
		ids, _ := c2Assembled(g, me.ID, before)
		c := effectstest.FindBattlefieldCardForTest(g, rigger)
		if c == nil {
			t.Fatal("the Rigger is gone")
		}
		if sacrifice {
			if effectstest.FindBattlefieldCardForTest(g, rock) != nil || len(ids) != 1 || c.Counters[game.CounterPlusOne] != 2 {
				t.Fatalf("sacrifice: rock on battlefield %v, assembled %d, counters %v", effectstest.FindBattlefieldCardForTest(g, rock) != nil, len(ids), c.Counters)
			}
		} else if effectstest.FindBattlefieldCardForTest(g, rock) == nil || len(ids) != 0 || c.Counters[game.CounterPlusOne] != 0 {
			t.Fatalf("declined: assembled %d, counters %v", len(ids), c.Counters)
		}
	}
}
