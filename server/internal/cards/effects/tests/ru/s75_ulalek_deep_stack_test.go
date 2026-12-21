package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s75_ulalek_deep_stack_test.go — #7021. Ulalek, Fused Atrocity copies
// every spell its controller controls each time its {C}{C} is paid, copies
// included (CR 707.10: a copy of a spell is a spell), so a table that keeps
// paying doubles the stack with each answer. A precon arena deal (m3c, seed
// 60000) reached thousands of copies, and the engine re-read the whole
// stack once per stack item for each new copy (the split-second recompute),
// so one answer never returned. The answer must stay linear in the stack.

// TestUlalekCopyAnswerOnADeepStackReadsTheBoardOncePerCopy puts a spell and
// ulalekDeepCopies copies of it on the stack, casts an Eldrazi spell on top,
// with dozens of permanents on the battlefield, and pays Ulalek's {C}{C}. The
// answer makes exactly one copy of each spell its controller controls, the
// Eldrazi spell included (the card's text, CR 707.10), and reads the board's
// split-second grants a bounded number of times per copy, however deep the
// stack: before #7021 it read them once per stack item for every copy, so
// the answer was cubic in the stack and the arena deal never returned.
func TestUlalekCopyAnswerOnADeepStackReadsTheBoardOncePerCopy(t *testing.T) {
	const (
		ulalekDeepCopies = 400
		// The arena's board held dozens of catalog permanents, each read
		// once per stack item for every copy.
		ulalekBoard = 40
	)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Ulalek, Fused Atrocity", "Legendary Creature — Eldrazi", gapb44UlalekOracle, 2, 5)
	for i := 0; i < ulalekBoard; i++ {
		effectstest.B12Push(g, me.ID, "Lhurgoyf", "Creature — Lhurgoyf", gapb44LhurgoyfOracle, 0, 1)
	}
	plain, eldrazi := uuid.New(), uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: plain, Name: "Test Instant", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	me.Hand.PushTop(game.Card{InstanceID: eldrazi, Name: "Test Eldrazi Instant", TypeLine: "Kindred Instant — Eldrazi", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CC")

	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the plain instant: %v", err)
	}
	// Copies made by an effect are not cast, so they trigger nothing.
	var copyErr error
	g.WithWriteLock(func() {
		copyErr = g.CopySpellTimesForEffect(game.SpellCopy{Spell: plain, Controller: me.ID, Times: ulalekDeepCopies})
	})
	if copyErr != nil {
		t.Fatalf("copy the plain instant: %v", copyErr)
	}
	if err := g.CastSpell(me.ID, eldrazi, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Eldrazi instant: %v", err)
	}
	spells := ulalekSpellsOnStack(g, me.ID)
	if want := ulalekDeepCopies + 2; spells != want {
		t.Fatalf("%d spells on the stack before Ulalek's trigger resolves, want %d", spells, want)
	}
	// Ulalek's trigger is on top: it resolves and asks for {C}{C}.
	effectstest.PassPriorityAroundTable(t, g)

	// Count the catalog reads of split-second grants the answer makes.
	reads := 0
	prev := game.CatalogSplitSecondGrants
	game.CatalogSplitSecondGrants = func(key string) []game.SplitSecondGrant {
		reads++
		return prev(key)
	}
	t.Cleanup(func() { game.CatalogSplitSecondGrants = prev })
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	game.CatalogSplitSecondGrants = prev

	// Every spell its controller controls, the Eldrazi spell among them,
	// once each; no other ability of theirs is on the stack to copy.
	if got, want := ulalekSpellsOnStack(g, me.ID), 2*spells; got != want {
		t.Errorf("%d spells on the stack after the answer, want %d (each of the %d copied once)", got, want, spells)
	}
	// A few board passes per copy (the recompute after it lands, a board
	// change refresh). Before #7021 it was one pass per stack item per
	// copy: about 2*spells passes for each, over 100 times this bound.
	if perCopy := reads / spells; perCopy > 8*(ulalekBoard+1) {
		t.Errorf("Ulalek's answer read split-second grants %d times for %d copies (%d per copy); each copy must read the board a bounded number of times, not once per stack item", reads, spells, perCopy)
	}
}

func ulalekSpellsOnStack(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, it := range g.StackMeta {
		if it != nil && it.Kind == game.StackItemSpell && it.Controller == controller {
			n++
		}
	}
	return n
}
