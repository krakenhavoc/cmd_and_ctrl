package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// primitive_justice_test.go — the S82 seam multiple-multikickers (#5634):
// two optional costs paid any number of times each (CR 601.2b), and a
// target count of one plus every payment (CR 601.2c).

const pjOracle = "cf38ac6e-e370-4ca5-90cd-26a1b812c63a"

func TestPrimitiveJusticeIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(pjOracle)
	if !ok {
		t.Fatal("not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("Completeness = %v, Caveats = %v", spec.Completeness, spec.Caveats)
	}
}

func pjTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	spell := effectstest.HandCardOf(g, me, "Primitive Justice", "Sorcery", "{1}{R}", pjOracle)
	var arts []uuid.UUID
	for _, n := range []string{"Art A", "Art B", "Art C", "Art D"} {
		arts = append(arts, effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: n, TypeLine: "Artifact"}))
	}
	return g, me, opp, spell, arts
}

// One {1}{R} and two {1}{G}: four artifacts destroyed, 2 life gained.
func TestPrimitiveJusticePaysBothCostsAnyNumberOfTimes(t *testing.T) {
	g, me, _, spell, arts := pjTable(t)
	life := me.Life
	effectstest.FloatMana(t, g, me, "{R}{R}{G}{G}{C}{C}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{
		OptionalCosts: []int{0, 1, 1}, Targets: effectstest.CardRefs(arts...), Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana left, want 0", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range arts {
		if g.Battlefield.Contains(id) {
			t.Error("an artifact survived")
		}
	}
	if me.Life != life+2 {
		t.Errorf("life %d, want %d (1 per {1}{G})", me.Life, life+2)
	}
}

// The count is exactly one plus the payments: more or fewer targets is
// refused, and the payments must be paid for.
func TestPrimitiveJusticeTargetCountFollowsThePayments(t *testing.T) {
	g, me, _, spell, arts := pjTable(t)
	effectstest.FloatMana(t, g, me, "{R}{R}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{
		OptionalCosts: []int{0}, Targets: effectstest.CardRefs(arts[0]), Strict: true}); err == nil {
		t.Fatal("one target with one extra payment was accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{
		Targets: effectstest.CardRefs(arts[0], arts[1]), Strict: true}); err == nil {
		t.Fatal("two targets with no extra payment were accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{
		OptionalCosts: []int{1}, Targets: effectstest.CardRefs(arts[0], arts[1]), Strict: true}); err == nil {
		t.Fatal("a {1}{G} payment was made from a pool with no green")
	}
	life := me.Life
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{
		OptionalCosts: []int{0}, Targets: effectstest.CardRefs(arts[0], arts[1]), Strict: true}); err != nil {
		t.Fatalf("cast with one {1}{R}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(arts[0]) || g.Battlefield.Contains(arts[1]) || !g.Battlefield.Contains(arts[2]) {
		t.Error("wrong artifacts destroyed")
	}
	if me.Life != life {
		t.Error("a {1}{R} payment gained life")
	}
}
