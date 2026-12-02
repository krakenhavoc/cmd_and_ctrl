package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const d125Titan = "f334c57b-0a57-4fbd-8798-948371d6589d"

func TestS82OldD125TitanIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(d125Titan)
	if !ok || spec.Name != "Hierophant Bio-Titan" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Hierophant Bio-Titan: %+v ok=%v", spec, ok)
	}
}

// Frenzied Metabolism through the real catalog entry: one counter takes {2}
// off, so a pool of {G}{G} and nine is one short, and ten more of it pays.
func TestS82OldD125FrenziedMetabolismDiscountsTwoPerCounter(t *testing.T) {
	g, me, _ := effectstest.TapTable(t)
	titan := effectstest.HandCardOf(g, me, "Hierophant Bio-Titan", "Creature — Tyranid", "{10}{G}{G}", d125Titan)
	bear := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{
			InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
			Owner: me.ID, Controller: me.ID, Counters: map[string]int{game.CounterPlusOne: 1},
		})
		effectstest.FillPoolColored(me, "G", 2)
		effectstest.FillPool(me, 7)
	})
	one := game.CastSpellParams{Strict: true, CounterSourceIDs: []uuid.UUID{bear}, CounterCounts: []int{1}}
	if err := g.CastSpell(me.ID, titan, one); err == nil {
		t.Fatal("one counter ({2} off) paid {10}{G}{G} with {G}{G} and seven")
	}
	g.WithWriteLock(func() { effectstest.FillPool(me, 1) })
	if err := g.CastSpell(me.ID, titan, one); err != nil {
		t.Fatalf("one counter and {G}{G} plus eight: %v", err)
	}
	if n := effectstestPlusOnes(g, bear); n != 0 {
		t.Errorf("%d counters left on the creature, want none", n)
	}
}

func TestS82OldD125TitanicAndWardArePrinted(t *testing.T) {
	spec, _ := effects.Lookup(d125Titan)
	if len(spec.BlockRules) != 1 {
		t.Fatalf("block rules = %d, want Titanic's one", len(spec.BlockRules))
	}
	if len(spec.Triggered) != 1 {
		t.Fatalf("triggers = %d, want ward's one", len(spec.Triggered))
	}
	if spec.AdditionalCost == nil || spec.AdditionalCost.RemoveCounters == nil || len(spec.SelfCostModifiers) != 1 {
		t.Fatalf("Frenzied Metabolism missing: %+v", spec.AdditionalCost)
	}
}

func effectstestPlusOnes(g *game.Game, id uuid.UUID) int {
	return effectstest.FindBattlefieldCardForTest(g, id).Counters[game.CounterPlusOne]
}
