package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f126_cards_test.go — S82 GAP7 batch f126 (#6479): the Alchemy
// cards built on seams S7-03 (seek) and S7-04 (perpetual changes).

const (
	f126SapOracle        = "b4cfcb3e-6f62-424f-b7c5-f9ba456e47c5"
	f126PursuitOracle    = "c28ffe4e-671d-41f0-b1cf-f3c8e5ac4c03"
	f126RimewallOracle   = "e5349833-6187-4639-b347-76c6493b17c2"
	f126PuppetRaiserOrcl = "e15e9024-0f84-4200-8105-c0863b2bfd45"
	f126ScourOracle      = "6c7d857c-25cc-4970-9cbc-c05f5e40a35a"
)

func TestF126EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f126SapOracle: "Sap Vitality", f126PursuitOracle: "Ravenous Pursuit",
		f126RimewallOracle: "Rimewall Protector", f126PuppetRaiserOrcl: "Puppet Raiser", f126ScourOracle: "Scour the Scene",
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

func f126Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 10; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f126Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f126HandCreature(me *game.Player, name string, p, tt int) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", Power: p, Toughness: tt, Owner: me.ID, Controller: me.ID})
	return id
}

// --- Sap Vitality --------------------------------------------------------

func TestF126SapVitalityDamagesThenPumpsAChosenCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	bear := f126HandCreature(me, "Grizzly Bears", 2, 2)
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Shock", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	effectstest.CastCatalogSpell(t, g, "Sap Vitality", "Instant", f126SapOracle, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil || !slices.Equal(p.ChooseCards, []uuid.UUID{bear}) {
		t.Fatalf("prompt %+v; want only the creature card in hand", p)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	f126Settle(t, g, me.ID)
	if g.Battlefield.Contains(victim) {
		t.Error("the 2/2 survived 3 damage")
	}
	if c := f126Card(g, bear); c.CurrentPower() != 5 || c.CurrentToughness() != 2 {
		t.Errorf("the chosen card is %d/%d, want 5/2", c.CurrentPower(), c.CurrentToughness())
	}
}

// --- Ravenous Pursuit ----------------------------------------------------

// A 5-power creature hits a 2/2: 3 excess damage, so the chosen creature
// card perpetually gets +3/+3. A 1-power creature deals no excess: +0/+0.
func TestF126RavenousPursuitPumpsByTheExcessDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	biter := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 5, 5)
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	bear := f126HandCreature(me, "Grizzly Bears", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Ravenous Pursuit", "Sorcery", f126PursuitOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: biter}, {Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	f126Settle(t, g, me.ID)
	if g.Battlefield.Contains(victim) {
		t.Error("the victim survived")
	}
	if c := f126Card(g, bear); c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
		t.Errorf("the chosen card is %d/%d, want 5/5 (2/2 plus 3 excess)", c.CurrentPower(), c.CurrentToughness())
	}

	// No excess damage: nothing is added.
	g2 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g2)
	me2, opp2 := g2.Seats[g2.Turn.ActiveSeat], g2.Seats[(g2.Turn.ActiveSeat+1)%len(g2.Seats)]
	biter2 := effectstest.B12Creature(g2, me2.ID, "Small Bear", "Creature — Bear", 1, 1)
	victim2 := effectstest.B12Creature(g2, opp2.ID, "Their Giant", "Creature — Giant", 3, 3)
	bear2 := f126HandCreature(me2, "Grizzly Bears", 2, 2)
	effectstest.CastCatalogSpell(t, g2, "Ravenous Pursuit", "Sorcery", f126PursuitOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: biter2}, {Kind: game.TargetCard, ID: victim2}})
	effectstest.PassPriorityAroundTable(t, g2)
	effectstest.AnswerChooseCards(t, g2, me2.ID, bear2)
	f126Settle(t, g2, me2.ID)
	if c := f126Card(g2, bear2); c.CurrentPower() != 2 || len(c.Perpetual) != 0 {
		t.Errorf("a no-excess bite changed the card: %d/%d, %d perpetual", c.CurrentPower(), c.CurrentToughness(), len(c.Perpetual))
	}
}

// --- Rimewall Protector --------------------------------------------------

func TestF126RimewallProtectorGivesGiantsAndWizardsWard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	giant := effectstest.B12Creature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	other := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	wizHand := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: wizHand, Name: "Apprentice", TypeLine: "Creature — Human Wizard", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	bearHand := f126HandCreature(me, "Bears in Hand", 2, 2)
	protector := effectstest.PushCatalogPermanent(g, me.ID, "Rimewall Protector", "Creature — Giant Wizard", f126RimewallOracle, false)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: protector}) })
	f126Settle(t, g, me.ID)
	has := func(id uuid.UUID) bool {
		for _, m := range f126Card(g, id).Perpetual {
			if m.Mod.Kind == game.ModGrantAbilities {
				return true
			}
		}
		return false
	}
	if !has(giant) || !has(wizHand) {
		t.Errorf("giant on the battlefield %v, wizard in hand %v; want both to have the perpetual ward", has(giant), has(wizHand))
	}
	if has(other) || has(bearHand) || has(protector) {
		t.Errorf("a non-Giant/Wizard (%v, %v) or the Protector itself (%v) gained the perpetual ward", has(other), has(bearHand), has(protector))
	}
}

// --- Puppet Raiser -------------------------------------------------------

func f126RaiserTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Puppet Raiser", "Creature — Zombie Wizard", f126PuppetRaiserOrcl, false)
	dead := effectstest.PushGraveyardPermanent(me, "Hill Giant", "Creature — Giant", "{2}{R}")
	four, three := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: three, Name: "Three Drop", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: four, Name: "Four Drop", TypeLine: "Creature — Bear", ManaCost: "{3}{G}", Owner: me.ID, Controller: me.ID})
	})
	return g, me, dead, four, three
}

func TestF126PuppetRaiserSeeksOneManaValueHigherWithMenace(t *testing.T) {
	g, me, dead, four, three := f126RaiserTable(t)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PickCard(t, g, me.ID, dead)
	f126Settle(t, g, me.ID)
	if !g.Exile.Contains(dead) {
		t.Fatal("the targeted creature card was not exiled")
	}
	if !me.Hand.Contains(four) || me.Hand.Contains(three) {
		t.Fatalf("hand has the 4-drop %v and the 3-drop %v; want only the 4-drop (3 + 1)", me.Hand.Contains(four), me.Hand.Contains(three))
	}
	if c := f126Card(g, four); !slices.Contains(c.PerpetualKeywords, "menace") {
		t.Errorf("the sought card has perpetual keywords %v, want menace", c.PerpetualKeywords)
	}
}

func TestF126PuppetRaiserFindsNothingWhenNoCardMatches(t *testing.T) {
	g, me, dead, four, _ := f126RaiserTable(t)
	g.WithWriteLock(func() {
		for i := range me.Library.Cards {
			if me.Library.Cards[i].InstanceID == four {
				me.Library.Cards[i].ManaCost = "{5}{G}"
			}
		}
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PickCard(t, g, me.ID, dead)
	f126Settle(t, g, me.ID)
	if !g.Exile.Contains(dead) || me.Hand.Contains(four) {
		t.Error("the exile did not happen, or a card of the wrong mana value was sought")
	}
}

// --- Scour the Scene -----------------------------------------------------

// The enter trigger makes a 2/2 white and blue Detective; each artifact I
// sacrifice lets me pick a creature card in hand or a creature I control
// (not an opponent's), which perpetually gets +1/+0.
func TestF126ScourTheSceneMakesADetectiveAndPumpsOnArtifactSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	scour := effectstest.PushCatalogPermanent(g, me.ID, "Scour the Scene", "Enchantment", f126ScourOracle, false)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: scour}) })
	f126Settle(t, g, me.ID)
	detectives := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.Power == 2 && c.Toughness == 2 && slices.Contains(c.Colors, "W") && slices.Contains(c.Colors, "U") {
			detectives++
		}
	}
	if detectives != 1 {
		t.Fatalf("%d white and blue 2/2 tokens, want 1", detectives)
	}

	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	handBear := f126HandCreature(me, "Hand Bear", 2, 2)
	relic := effectstest.B12Permanent(g, me.ID, "Relic", "Artifact")
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(relic); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil || slices.Contains(p.ChooseCards, theirs) || !slices.Contains(p.ChooseCards, mine) || !slices.Contains(p.ChooseCards, handBear) {
		t.Fatalf("prompt %+v; want my creatures and my hand's creature card, not the opponent's", p)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, handBear)
	f126Settle(t, g, me.ID)
	if c := f126Card(g, handBear); c.CurrentPower() != 3 || c.CurrentToughness() != 2 {
		t.Errorf("the chosen card is %d/%d, want 3/2", c.CurrentPower(), c.CurrentToughness())
	}
}
