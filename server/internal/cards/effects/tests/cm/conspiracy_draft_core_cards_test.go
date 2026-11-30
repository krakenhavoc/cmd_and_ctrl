package testscm

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The cards the Conspiracy draft-notes seam alone unlocks (#6102): their
// draft-time text is carried out by internal/draft, which notes a number
// or a player (CR 905.2b), and their game text reads the note.

const (
	cdPyreticHunterOracle      = "6ea507d3-2b8d-4f08-824c-0de0ae214da5"
	cdLurkingAutomatonOracle   = "412fbf73-a471-42ad-83fe-14f19e4e9595"
	cdGarbageFireOracle        = "8ddbb63c-7f52-431b-bb82-e020b1c3749a"
	cdCustodiPeacekeeperOracle = "abd78909-72dc-4d36-8990-39995fd071da"
	cdCogworkTrackerOracle     = "c60ba5e9-dbfa-441b-a96f-9cc7fdfd2d76"
)

func TestConspiracyDraftCoreCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		cdPyreticHunterOracle:      "Pyretic Hunter",
		cdLurkingAutomatonOracle:   "Lurking Automaton",
		cdGarbageFireOracle:        "Garbage Fire",
		cdCustodiPeacekeeperOracle: "Custodi Peacekeeper",
		cdCogworkTrackerOracle:     "Cogwork Tracker",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// numberNoted gives the player the notes of a draft (CR 905.2b).
func numberNoted(g *game.Game, player uuid.UUID, card string, numbers ...int) {
	rec := &game.DraftRecord{Seat: 0}
	for _, n := range numbers {
		rec.Notes = append(rec.Notes, game.DraftNote{Card: card, Kind: game.DraftNoteNumber, Number: n})
	}
	g.SetDraftRecordForTest(player, rec)
}

// Pyretic Hunter: "This creature enters with X +1/+1 counters on it,
// where X is the highest number you noted for cards named Pyretic
// Hunter." Two Hunters drafted noted 3 and 7: it enters with 7.
func TestPyreticHunterEntersWithTheHighestNumberNoted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	numberNoted(g, me.ID, "Pyretic Hunter", 3, 7)
	// A note for another name is not read.
	hunter := effectstest.CastHoldCreature(t, g, "Pyretic Hunter", "Creature — Elemental Cat", cdPyreticHunterOracle, 0, 0)
	if got := effectstest.CounterCount(g, hunter, game.CounterPlusOne); got != 7 {
		t.Fatalf("%d +1/+1 counters, want 7", got)
	}
	if p, tough := effectstest.PtOf(t, g, hunter); p != 7 || tough != 7 {
		t.Errorf("the Hunter is %d/%d, want 7/7", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, hunter, "menace") {
		t.Error("the Hunter has no menace")
	}
}

// Outside a draft nothing was noted (#5724's blank value): the Hunter
// enters with no counters and dies as a 0/0 (CR 704.5f).
func TestPyreticHunterOutsideADraftDiesAsAZeroZero(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Pyretic Hunter", TypeLine: "Creature — Elemental Cat", OracleID: cdPyreticHunterOracle,
		ScryfallID: "printed-0-0", Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(id) {
		t.Error("a Hunter with nothing noted stayed on the battlefield")
	}
}

// Lurking Automaton reads its own name's notes, not another card's.
func TestLurkingAutomatonReadsOnlyItsOwnNotes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.SetDraftRecordForTest(me.ID, &game.DraftRecord{Notes: []game.DraftNote{
		{Card: "Lurking Automaton", Kind: game.DraftNoteNumber, Number: 4},
		{Card: "Pyretic Hunter", Kind: game.DraftNoteNumber, Number: 11},
	}})
	auto := effectstest.CastHoldCreature(t, g, "Lurking Automaton", "Artifact Creature — Construct", cdLurkingAutomatonOracle, 0, 0)
	if got := effectstest.CounterCount(g, auto, game.CounterPlusOne); got != 4 {
		t.Fatalf("%d +1/+1 counters, want 4", got)
	}
}

// Garbage Fire deals damage equal to its caster's highest note.
func TestGarbageFireDealsTheHighestNumberNoted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	numberNoted(g, me.ID, "Garbage Fire", 2, 5)
	// The opponent's notes are not the caster's.
	numberNoted(g, foe.ID, "Garbage Fire", 14)
	big := effectstest.B12Creature(g, foe.ID, "Big", "Creature — Giant", 6, 6)
	small := effectstest.B12Creature(g, foe.ID, "Small", "Creature — Giant", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Garbage Fire", "Instant", cdGarbageFireOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(big) {
		t.Fatal("5 damage killed a 6/6")
	}
	effectstest.CastCatalogSpell(t, g, "Garbage Fire", "Instant", cdGarbageFireOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: small}})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(small) {
		t.Fatal("5 damage did not kill a 5/5")
	}
}

// Outside a draft Garbage Fire deals no damage.
func TestGarbageFireOutsideADraftDealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	one := effectstest.B12Creature(g, foe.ID, "One", "Creature — Bear", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Garbage Fire", "Instant", cdGarbageFireOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: one}})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(one) {
		t.Fatal("Garbage Fire with nothing noted killed a 1/1")
	}
}

// Custodi Peacekeeper taps a creature whose power is at most the highest
// note; a creature with more power is not a legal target (CR 115.1).
func TestCustodiPeacekeeperTapsOnlyUpToTheNotedPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	numberNoted(g, me.ID, "Custodi Peacekeeper", 3)
	keeper := effectstest.B12Push(g, me.ID, "Custodi Peacekeeper", "Creature — Human Cleric", cdCustodiPeacekeeperOracle, 2, 3)
	three := effectstest.B12Creature(g, foe.ID, "Three", "Creature — Bear", 3, 3)
	four := effectstest.B12Creature(g, foe.ID, "Four", "Creature — Bear", 4, 4)
	effectstest.AdvanceToMain(t, g)

	err := effectstest.RavB2Activate(t, g, me.ID, keeper, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: four}},
	}, "W")
	if err == nil {
		t.Fatal("the Peacekeeper targeted a 4-power creature with 3 noted")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, keeper, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: three}},
	}, "W")
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, three) {
		t.Fatal("the 3-power creature was not tapped")
	}
}

// Outside a draft the bound is 0: a 1-power creature is not a target.
func TestCustodiPeacekeeperOutsideADraftTapsNothingWithPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	foe := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	keeper := effectstest.B12Push(g, me.ID, "Custodi Peacekeeper", "Creature — Human Cleric", cdCustodiPeacekeeperOracle, 2, 3)
	one := effectstest.B12Creature(g, foe.ID, "One", "Creature — Bear", 1, 1)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.RavB2Activate(t, g, me.ID, keeper, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: one}},
	}, "W"); err == nil {
		t.Fatal("the Peacekeeper targeted a 1-power creature with nothing noted")
	}
}

// trackerAtDeclareAttackers puts Cogwork Tracker under seat 0, which
// noted the player of draft seat `noted`; seat i of the table is draft
// seat i. It walks to seat 0's next declare-attackers step.
func trackerAtDeclareAttackers(t *testing.T, noted *int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	for i, p := range g.Seats {
		rec := &game.DraftRecord{Seat: i}
		if i == 0 && noted != nil {
			rec.Notes = []game.DraftNote{{Card: "Cogwork Tracker", Kind: game.DraftNotePlayer, Seat: *noted}}
		}
		g.SetDraftRecordForTest(p.ID, rec)
	}
	// Pushed once seat 0's first combat is behind it, so walking to its
	// next turn does not owe an attack on the way.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	tracker := effectstest.PushDiesCreatureForTest(g, g.Seats[0].ID, "Cogwork Tracker", cdCogworkTrackerOracle,
		"Artifact Creature — Dog Construct", 4, 4)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	return g, tracker
}

// Cogwork Tracker: "This creature attacks a player you noted for cards
// named Cogwork Tracker each combat if able." CR 508.1d: an attack on
// another player obeys one requirement where the noted player obeys two,
// so it is refused.
func TestCogworkTrackerMustAttackTheNotedPlayer(t *testing.T) {
	two := 2
	g, tracker := trackerAtDeclareAttackers(t, &two)
	if err := g.PassPriority(); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("pass with the Tracker home = %v, want ErrAttackRequirement", err)
	}
	if err := g.DeclareAttacker(tracker, g.Seats[1].ID); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("attacking a player not noted = %v, want ErrAttackRequirement", err)
	}
	if err := g.DeclareAttacker(tracker, g.Seats[2].ID); err != nil {
		t.Fatalf("attacking the noted player: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Errorf("pass with the Tracker attacking the noted player: %v", err)
	}
}

// With nobody noted (outside a draft, or a Tracker opened from its own
// pack), only "attacks each combat if able" binds: any player will do.
func TestCogworkTrackerWithNobodyNotedAttacksAnyone(t *testing.T) {
	g, tracker := trackerAtDeclareAttackers(t, nil)
	if err := g.PassPriority(); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("pass with the Tracker home = %v, want ErrAttackRequirement", err)
	}
	if err := g.DeclareAttacker(tracker, g.Seats[3].ID); err != nil {
		t.Fatalf("attacking any player: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Errorf("pass: %v", err)
	}
}

// A noted player who is not at this table owes nothing.
func TestCogworkTrackerNotedPlayerAtAnotherTable(t *testing.T) {
	seven := 7
	g, tracker := trackerAtDeclareAttackers(t, &seven)
	if err := g.DeclareAttacker(tracker, g.Seats[1].ID); err != nil {
		t.Fatalf("attacking a player here when the noted one is elsewhere: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Errorf("pass: %v", err)
	}
}
