package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The division a copied ability was announced with stays as it was, and goes
// with the target slots to the copy's new targets (CR 707.10, CR 115.7f).

const (
	copyDivisionAgrusKos    = "3d19823a-dbb8-4384-81f4-5c6818b7f46d"
	copyDivisionMyojin      = "1cb42cf5-ae69-46c5-b2ff-d2c1cd60099b"
	copyDivisionDisassembly = "26eb864c-da34-4896-9e67-32efe441d28d"
)

// Agrus Kos: "copy that ability for each other creature you control that
// ability could target. Each copy targets a different one of those creatures."
// Myojin of Towering Might distributes eight +1/+1 counters, all on Agrus Kos.
func TestAgrusKosCopiesOfADividedAbilityKeepTheDivision(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	agrus := effectstest.B12Push(g, me.ID, "Agrus Kos, Eternal Soldier", "Legendary Creature — Spirit Soldier", copyDivisionAgrusKos, 3, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	myojin := effectstest.PushTestPermanent(g, me.ID, game.Card{
		Name: "Myojin of Towering Might", TypeLine: "Legendary Creature — Spirit", OracleID: copyDivisionMyojin,
		Power: 8, Toughness: 8, Counters: map[string]int{game.CounterIndestructible: 1},
	})
	if err := g.ActivateCatalogAbility(me.ID, myojin, 0, game.ActivateAbilityParams{
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: agrus}},
		Distribution: map[uuid.UUID]int{agrus: 8},
	}); err != nil {
		t.Fatalf("activate the Myojin: %v", err)
	}
	for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, me.ID); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	effectstest.B10AddMana(me, "C", "W")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	// Controls, pass today: the original's counters, and the copy on the Bear
	// did resolve (it gave trample).
	if n := effectstest.CounterCount(g, agrus, game.CounterPlusOne); n != 8 {
		t.Fatalf("Agrus Kos has %d counters, want 8", n)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Fatal("the Bear has no trample: no copy targeted it")
	}
	for name, id := range map[string]uuid.UUID{"the Bear": bear, "the Myojin": myojin} {
		if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 8 {
			t.Errorf("%s has %d counters from its copy, want 8", name, n)
		}
	}
}

// Some Disassembly Required, copied with "you may choose new targets for the
// copy": the new target gets the share announced for the target it replaces.
func TestACopyOfSomeDisassemblyRequiredGivesItsNewTargetTheKeywords(t *testing.T) {
	for _, newTarget := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		sdr := effectstest.GaPut(g, me.ID, "Some Disassembly Required", "Enchantment", copyDivisionDisassembly)
		fodder := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Fodder", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying", "haste"}})
		a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
		b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
		effectstest.B06AddMana(me, "B")
		if err := g.ActivateCatalogAbility(me.ID, sdr, 0, game.ActivateAbilityParams{
			Strict: true, SacrificeIDs: []uuid.UUID{fodder}, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: a}},
		}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		var ability uuid.UUID
		for id, it := range g.StackMeta {
			if it != nil && it.Kind == game.StackItemActivated && it.SourceCardID == sdr {
				ability = id
			}
		}
		g.WithWriteLock(func() {
			if err := g.CopyAbilityForEffect(ability, me.ID, true); err != nil {
				t.Fatalf("copy: %v", err)
			}
		})
		p := effectstest.CopyPromptFor(g, me.ID)
		if p == nil {
			t.Fatal("no new-targets prompt for the copy")
		}
		pick := a
		if newTarget {
			pick = b
		}
		if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: pick}); err != nil {
			t.Fatalf("pick the copy's target: %v", err)
		}
		// Only the copy resolves.
		g.WithWriteLock(func() {
			if err := g.CounterTargetForEffect(ability); err != nil {
				t.Fatalf("counter the original: %v", err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		for _, kw := range []string{"flying", "haste"} {
			if !effectstest.HasEffectiveKeyword(t, g, pick, kw) {
				t.Errorf("new target %v: the copy's target lacks %s", newTarget, kw)
			}
		}
	}
}
