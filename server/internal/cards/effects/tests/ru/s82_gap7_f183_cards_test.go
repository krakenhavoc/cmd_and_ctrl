package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f183_cards_test.go — S82 GAP7 batch f183 (#6479): the cards on
// seam S7-13, conjure a duplicate, that need nothing else. The rest of the
// batch is skipped; see the commit message.

const (
	f183OracleAce   = "1d15c566-d96d-454d-a4fe-eea8e6aed415"
	f183OracleThree = "0b5af0a4-e22c-4250-8f10-54b4bff808e4"
)

func TestF183EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{f183OracleAce: "Ace Flockbringer", f183OracleThree: "Three Tree Battalion"} {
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

func f183Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f183Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for range 8 {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

// f183ConjuredIn lists the conjured cards named `name` in a zone.
func f183ConjuredIn(z *game.Zone, name string) []game.Card {
	var out []game.Card
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// --- Ace Flockbringer -----------------------------------------------------

// A creature spell without flying conjures a duplicate into my hand that
// perpetually has flying; the second one this turn does not trigger; a
// creature spell with flying does not either.
func TestF183AceFlockbringerDuplicatesTheFirstGroundedCreatureSpellEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Ace Flockbringer", "Creature — Bird Scout", f183OracleAce, false)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)

	// A flying creature spell: nothing.
	flyer := game.Card{InstanceID: uuid.New(), Name: "Sky Bird", TypeLine: "Creature — Bird", Keywords: []string{"flying"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() { me.Hand.PushTop(flyer) })
	if err := g.CastSpell(me.ID, flyer.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast flyer: %v", err)
	}
	f183Settle(t, g, me.ID)
	if len(f183ConjuredIn(me.Hand, "Sky Bird")) != 0 {
		t.Fatal("a creature spell with flying triggered the ability")
	}

	cast := func(name string) {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", name, err)
		}
		f183Settle(t, g, me.ID)
	}
	cast("Grizzly One")
	dups := f183ConjuredIn(me.Hand, "Grizzly One")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates of the first spell in hand, want 1", len(dups))
	}
	if d := f183Card(g, dups[0].InstanceID); !slices.Contains(d.PerpetualKeywords, "flying") {
		t.Errorf("the duplicate's perpetual keywords %v, want flying", d.PerpetualKeywords)
	}
	cast("Grizzly Two")
	if len(f183ConjuredIn(me.Hand, "Grizzly Two")) != 0 {
		t.Error("the ability triggered a second time in one turn")
	}
}

// --- Three Tree Battalion -------------------------------------------------

func f183Three(t *testing.T, pick func(prompt *game.PendingChoice, small, big uuid.UUID) []uuid.UUID) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	big := effectstest.SeedLibraryTop(me, "Big Beast", "Creature — Beast", "{4}{G}")
	small := effectstest.SeedLibraryTop(me, "Small Beast", "Creature — Beast", "{1}{W}")
	for range 4 {
		effectstest.SeedLibraryTop(me, "Filler", "Sorcery", "{1}")
	}
	g.WithWriteLock(func() {
		for i := range me.Library.Cards {
			if me.Library.Cards[i].InstanceID == small {
				me.Library.Cards[i].Power, me.Library.Cards[i].Toughness = 3, 3
			}
		}
	})
	effectstest.CastCatalogSpell(t, g, "Three Tree Battalion", "Instant", f183OracleThree, nil)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChooseCards(g, me.ID)
	if prompt == nil {
		t.Fatalf("no choose-cards prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveChooseCards(prompt.ID, me.ID, []uuid.UUID{big}); err == nil {
		t.Fatal("a creature with mana value 5 was put onto the battlefield")
	}
	if err := g.ResolveChooseCards(prompt.ID, me.ID, pick(prompt, small, big)); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	f183Settle(t, g, me.ID)
	return g, me, small, big
}

// The creature I put onto the battlefield and a duplicate of it, which has
// base power and toughness 1/1 and is a conjured card; the rest go to the
// bottom of the library.
func TestF183ThreeTreeBattalionPutsACreatureAndDuplicatesIt(t *testing.T) {
	g, me, small, big := f183Three(t, func(_ *game.PendingChoice, small, _ uuid.UUID) []uuid.UUID { return []uuid.UUID{small} })
	if !g.Battlefield.Contains(small) {
		t.Fatal("the mana value 2 creature did not enter")
	}
	if c := f183Card(g, small); c.CurrentPower() != 3 {
		t.Errorf("the original is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
	dups := f183ConjuredIn(g.Battlefield, "Small Beast")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates on the battlefield, want 1", len(dups))
	}
	if d := f183Card(g, dups[0].InstanceID); d.CurrentPower() != 1 || d.CurrentToughness() != 1 {
		t.Errorf("the duplicate is %d/%d, want base 1/1", d.CurrentPower(), d.CurrentToughness())
	}
	if !me.Library.Contains(big) {
		t.Error("the rest did not stay in the library")
	}
}

// "You may": declining puts nothing and conjures nothing.
func TestF183ThreeTreeBattalionMayDecline(t *testing.T) {
	g, _, small, _ := f183Three(t, func(*game.PendingChoice, uuid.UUID, uuid.UUID) []uuid.UUID { return nil })
	if g.Battlefield.Contains(small) || len(f183ConjuredIn(g.Battlefield, "Small Beast")) != 0 {
		t.Error("declining still put or conjured a creature")
	}
}
