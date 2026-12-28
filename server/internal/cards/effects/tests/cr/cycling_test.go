package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Every cycling card in the catalog declares exactly one hand ability
// that discards itself, and none of them declares a cost component
// that needs a permanent.
func TestCyclingCardsDeclareAHandAbility(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, mana string
		// tutors is a typecycling row, which searches out its card
		// rather than drawing one.
		tutors bool
	}{
		{"Raffine's Tower", effectstest.RaffinesTowerOracle, "{3}", false},
		{"Ketria Triome", effectstest.KetriaTriomeOracle, "{3}", false},
		{"Indatha Triome", effectstest.IndathaTriomeOracle, "{3}", false},
		{"Marauding Mako", effectstest.MaraudingMakoOracle, "{2}", false},
		{"Scrounging Skyray", effectstest.ScroungingSkyrayOracle, "{2}", false},
		{"Magmakin Artillerist", effectstest.MagmakinArtilleristOracl, "{1}{R}", false},
		{"Sylvan Reclamation", effectstest.SylvanReclamationOracle, "{2}", true},
	} {
		abilities := game.ActivatedAbilitiesForCard(game.Card{OracleID: tc.oracle})
		if len(abilities) != 1 {
			t.Errorf("%s: %d activated abilities, want the one cycling ability", tc.name, len(abilities))
			continue
		}
		ab := abilities[0]
		if !ab.Cycling {
			t.Errorf("%s: not marked as a cycling ability, so EventCycle never fires", tc.name)
		}
		if !ab.Cost.DiscardSelf {
			t.Errorf("%s: cost %+v does not discard the card", tc.name, ab.Cost)
		}
		if ab.Cost.Mana != tc.mana {
			t.Errorf("%s: cycling cost %q, want %q", tc.name, ab.Cost.Mana, tc.mana)
		}
		if !game.AbilityFunctionsFromZone(ab, game.ZoneHand) {
			t.Errorf("%s: the cycling ability does not function from hand", tc.name)
		}
		if game.AbilityFunctionsFromZone(ab, game.ZoneBattlefield) {
			t.Errorf("%s: the cycling ability is offered on the battlefield too", tc.name)
		}
		if why := game.AbilityNeedsPermanentSource(ab.Cost); why != "" {
			t.Errorf("%s: cycling declares %s, which needs a permanent", tc.name, why)
		}
		// #2457: the row declares the card it turns this one into, so
		// the bot can price the card as a cheaper discard.
		want := game.Purpose{Answers: game.AnswerValue, Draws: 1}
		if tc.tutors {
			want = game.Purpose{Answers: game.AnswerValue, Tutors: 1, TutorsLandToHand: 1}
		}
		if tc.name == "Magmakin Artillerist" {
			// #8753: and what its own cycle trigger does.
			want.CycledPayoff, want.DamageEachOpponent = true, 1
		}
		if ab.Purpose != want {
			t.Errorf("%s: purpose %+v, want %+v", tc.name, ab.Purpose, want)
		}
	}
}

// Ketria Triome: cycling {3} bins the land and draws a card. The land
// half still works, which is what the caveat used to be protecting.
func TestKetriaTriomeCyclesForACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id, me := effectstest.CycleFromHand(t, g, "Ketria Triome", "Land — Forest Island Mountain", effectstest.KetriaTriomeOracle, "{C}{C}{C}")
	if !me.Graveyard.Contains(id) {
		t.Fatal("the cycled Triome is not in the graveyard")
	}
	before := len(me.Hand.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != before+1 {
		t.Errorf("hand %d -> %d, want the cycling draw", before, got)
	}
}

// Raffine's Tower: the same, one colour wheel over — the assertion the
// Esper tri-land's own caveat used to stand in for.
func TestRaffinesTowerCyclesForACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id, me := effectstest.CycleFromHand(t, g, "Raffine's Tower", "Land — Plains Island Swamp", effectstest.RaffinesTowerOracle, "{C}{C}{C}")
	if !me.Graveyard.Contains(id) {
		t.Fatal("the cycled Tower is not in the graveyard")
	}
	before := len(me.Hand.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != before+1 {
		t.Errorf("hand %d -> %d, want the cycling draw", before, got)
	}
}

// Marauding Mako and Scrounging Skyray watch discards, and a cycling's
// cost IS a discard — so cycling one feeds the other, which is the
// whole reason the cost goes through the one discard helper.
func TestCyclingFeedsADiscardWatcher(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	mako := effectstest.PushCatalogPermanent(g, me.ID, "Marauding Mako", "Creature — Shark Pirate", effectstest.MaraudingMakoOracle, false)

	id, _ := effectstest.CycleFromHand(t, g, "Scrounging Skyray", "Creature — Fish Pirate", effectstest.ScroungingSkyrayOracle, "{C}{C}")
	if !me.Graveyard.Contains(id) {
		t.Fatal("the cycled Skyray is not in the graveyard")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOn(g, mako, game.CounterPlusOne); got != 1 {
		t.Errorf("Mako has %d +1/+1 counters, want 1 from the cycling's discard", got)
	}
}

// Magmakin Artillerist: cycling it deals 2 to each opponent — 1 from
// the DISCARD trigger on a copy left on the battlefield (the cycling
// activation's cost is a discard), and 1 from the cycled copy's own
// "when you cycle this card" trigger, which fires from the graveyard
// via InGraveyard (#925, closing the ADR 0062 Decision 7 gap #1392
// asked about).
func TestMagmakinArtilleristCyclesForTwoDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Magmakin Artillerist", "Creature — Elemental Pirate", effectstest.MagmakinArtilleristOracl, false)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	before := opp.Life

	id, _ := effectstest.CycleFromHand(t, g, "Magmakin Artillerist", "Creature — Elemental Pirate", effectstest.MagmakinArtilleristOracl, "{C}{R}")
	if !me.Graveyard.Contains(id) {
		t.Fatal("the cycled Artillerist is not in the graveyard")
	}
	// Both triggers are the same player's (CR 603.3b), so they queue a
	// trigger_order prompt before either goes on the stack.
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - opp.Life; got != 2 {
		t.Errorf("opponent lost %d life, want 2 (1 from the discard trigger, 1 from the cycled copy's own cycle trigger)", got)
	}
}

// Sylvan Reclamation: basic landcycling searches instead of drawing
// (CR 702.29e), and finds only BASIC land cards — a Triome is a land
// with basic land TYPES, not a basic land card.
func TestSylvanReclamationBasicLandcyclesForABasic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := effectstest.SeedSearchLibrary(me,
		effectstest.SearchTestLand("Forest", "Basic Land — Forest"),
		effectstest.SearchTestLand("Island", "Basic Land — Island"),
		effectstest.SearchTestLand("Ketria Triome", "Land — Forest Island Mountain"),
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"},
	)
	forest, island := ids[0], ids[1]

	id, _ := effectstest.CycleFromHand(t, g, "Sylvan Reclamation", "Instant", effectstest.SylvanReclamationOracle, "{C}{C}")
	if !me.Graveyard.Contains(id) {
		t.Fatal("the landcycled instant is not in the graveyard")
	}
	handBefore := len(me.Hand.Cards)
	libraryBefore := len(me.Library.Cards)
	effectstest.PassPriorityAroundTable(t, g)

	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt after landcycling")
	}
	if len(c.SearchCards) != 2 {
		t.Fatalf("search offers %d cards, want the two basics %v %v", len(c.SearchCards), forest, island)
	}
	for _, got := range c.SearchCards {
		if got != forest && got != island {
			t.Errorf("search offers %v, which is not a basic land card", got)
		}
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{forest}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	if got := len(me.Hand.Cards); got != handBefore+1 {
		t.Errorf("hand %d -> %d, want the fetched basic", handBefore, got)
	}
	if !me.Hand.Contains(forest) {
		t.Error("the basic land did not reach the hand")
	}
	// "then shuffle" — CR 702.29e. One card left the library.
	if got := len(me.Library.Cards); got != libraryBefore-1 {
		t.Errorf("library %d -> %d, want one card taken", libraryBefore, got)
	}
}

// Fauna Shaman: the general discard component. The creature card is
// discarded at ANNOUNCE — so it is in the graveyard while the ability
// is still on the stack — and the search follows at resolution.
func TestFaunaShamanDiscardsACreatureToTutor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	shaman := effectstest.PushCatalogPermanent(g, me.ID, "Fauna Shaman", "Creature — Elf Shaman", effectstest.FaunaShamanOracle, false)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	bear := effectstest.PushCatalogHandCard(me, "Bear", "Creature — Bear", "")
	bolt := effectstest.PushCatalogHandCard(me, "Bolt", "Instant", "")
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Wolf", TypeLine: "Creature — Wolf"},
		game.Card{Name: "Elk", TypeLine: "Creature — Elk"},
		game.Card{Name: "Shock", TypeLine: "Instant"},
	)
	wolf, elk := ids[0], ids[1]
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}

	// The instant is not a legal payment for "a creature card".
	if err := g.ActivateCatalogAbility(me.ID, shaman, 0, game.ActivateAbilityParams{
		DiscardIDs: []uuid.UUID{bolt},
	}); err == nil {
		t.Fatal("an instant paid a \"discard a creature card\" cost")
	}
	if err := g.ActivateCatalogAbility(me.ID, shaman, 0, game.ActivateAbilityParams{
		DiscardIDs: []uuid.UUID{bear},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !me.Graveyard.Contains(bear) {
		t.Error("the discard cost was not paid at announce")
	}
	if !me.Hand.Contains(bolt) {
		t.Error("the discard took a card the activator did not name")
	}

	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if len(c.SearchCards) != 2 {
		t.Fatalf("search offers %d cards, want the two creature cards %v %v", len(c.SearchCards), wolf, elk)
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{wolf}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	if !me.Hand.Contains(wolf) {
		t.Error("the tutored creature did not reach the hand")
	}
}

// WheneverYouCycle is the battlefield-watcher constructor: it fires
// for the cycling player and nobody else.
func TestWheneverYouCycleWatchesTheCyclingPlayer(t *testing.T) {
	trig := effects.WheneverYouCycle("probe", func(*game.Game, *game.StackItem) error { return nil })
	if len(trig.Watches) != 1 || trig.Watches[0] != game.EventCycle {
		t.Fatalf("watches %v, want EventCycle", trig.Watches)
	}
	me, them := uuid.New(), uuid.New()
	source := &game.Card{Controller: me}
	if !trig.AppliesTo(game.Event{Kind: game.EventCycle, Actor: me}, source, game.Characteristic{}, nil) {
		t.Error("did not fire for its own controller's cycling")
	}
	if trig.AppliesTo(game.Event{Kind: game.EventCycle, Actor: them}, source, game.Characteristic{}, nil) {
		t.Error("fired for an opponent's cycling")
	}
}

// #2457: transmute turns its card into another card from the library,
// and says so, like typecycling. It is sorcery speed, so it declares no
// Answers (ADR 0142 decision 1).
func TestTransmuteDeclaresATutor(t *testing.T) {
	if got, want := effects.Transmute("{1}{U}{U}").Purpose, (game.Purpose{Tutors: 1}); got != want {
		t.Errorf("transmute purpose %+v, want %+v", got, want)
	}
}
