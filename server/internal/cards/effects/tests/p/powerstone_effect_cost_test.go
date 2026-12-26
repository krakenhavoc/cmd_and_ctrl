package testsp

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// powerstone_effect_cost_test.go — tap54 (#8371). A cost an effect asks a
// player to pay (ward, "counter it unless its controller pays", Rhystic
// Study's tax) casts no spell, so a Powerstone's {C} ("can't be spent to
// cast a nonartifact spell") pays it. Before, these payments ran under the
// zero spend context, an unknown purpose that the clause refuses. So the
// {C} a player had tapped sat in the pool, the "pay" answer wasn't
// offered, and the spell was countered.

const tap54NeverwinterHydraOracle = "e71e7a68-d96e-4ebb-8d4f-9c45ff8b8b66"

// tap54WardPrompt casts Doom Blade from the opponent at a Neverwinter
// Hydra (ward {4}) and passes until the ward's payment is asked of them.
func tap54WardPrompt(t *testing.T) (g *game.Game, opp *game.Player, hydra, blade uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	opp = g.Seats[1]
	hydra = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Neverwinter Hydra", TypeLine: "Creature — Hydra", OracleID: tap54NeverwinterHydraOracle,
		Counters: map[string]int{"+1/+1": 4}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	blade = effectstest.CastAtWardedCreature(t, g, opp, hydra)
	for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, opp.ID); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !effectstest.HasPayUnlessFor(g, opp.ID) {
		t.Fatal("no ward payment prompt for the spell's controller")
	}
	return g, opp, hydra, blade
}

// tap54PayOffered reports whether the enumerator offers `seat` a "pay"
// answer to its pay-unless prompt.
func tap54PayOffered(g *game.Game, seat uuid.UUID) bool {
	for _, m := range legal.EnumerateFor(g, seat) {
		if m.Kind == legal.KindChoice && strings.Contains(string(m.Params), `"apply":true`) {
			return true
		}
	}
	return false
}

// Ward {4} paid with a Powerstone's {C} and three more.
func TestPowerstoneManaPaysAWardCost(t *testing.T) {
	g, opp, hydra, blade := tap54WardPrompt(t)
	g.WithWriteLock(func() {
		opp.ManaPool.AddMana(game.ManaToken{Color: "C", Restrictions: []string{game.ManaRestrictNotNonartifactSpell}})
		opp.ManaPool.AddMana(effectstest.ManaTokens("C", "C", "C")...)
	})
	if !tap54PayOffered(g, opp.ID) {
		t.Fatal("the ward's pay answer is not offered with a Powerstone's {C} and three {C} floating")
	}
	effectstest.AnswerPayUnless(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(hydra) || !opp.Graveyard.Contains(blade) {
		t.Error("the ward was paid, so Doom Blade should have resolved and destroyed the Hydra")
	}
	if got := opp.ManaPool.Total(); got != 0 {
		t.Errorf("pool holds %d mana after paying ward {4}, want 0", got)
	}
}

// Guard: mana made only for casting (Ancient Ziggurat's kind) still can't
// pay a ward: the "pay" answer is not offered.
func TestCastOnlyManaStillCannotPayAWardCost(t *testing.T) {
	g, opp, _, _ := tap54WardPrompt(t)
	g.WithWriteLock(func() {
		opp.ManaPool.AddMana(game.ManaToken{Color: "C", Restrictions: []string{game.ManaRestrictCast}})
		opp.ManaPool.AddMana(effectstest.ManaTokens("C", "C", "C")...)
	})
	if tap54PayOffered(g, opp.ID) {
		t.Error("cast-only mana was offered for a ward payment")
	}
}

// The matcher: an effect's cost is a known payment that casts nothing.
func TestEffectCostSpendAdmitsOnlyTheNoCastClauses(t *testing.T) {
	spend := game.EffectCostSpend(game.SpendPurposeUnknown)
	if spend.Purpose != game.SpendPurposeEffectCost {
		t.Fatalf("purpose = %q, want %q", spend.Purpose, game.SpendPurposeEffectCost)
	}
	if got := game.EffectCostSpend(game.SpendPurposeCumulativeUpkeep).Purpose; got != game.SpendPurposeCumulativeUpkeep {
		t.Errorf("a cumulative upkeep's own purpose became %q", got)
	}
	for _, tc := range []struct {
		tag  string
		want bool
	}{
		{game.ManaRestrictNotNonartifactSpell, true},
		{game.ManaRestrictNotCast, true},
		{game.ManaRestrictNotFromHand, true},
		{game.ManaRestrictCast, false},
		{game.ManaRestrictActivate, false},
		{game.ManaRestrictCumulativeUpkeep, false},
		{game.ManaRestrictTurnFaceUp, false},
		{game.ManaRestrictColorless, false},
		{game.ManaRestrictType("Creature"), false},
		{game.ManaRestrictNotType("Creature"), false},
	} {
		tok := game.ManaToken{Color: "C", Restrictions: []string{tc.tag}}
		pool := game.ManaPool{}
		pool.AddMana(tok)
		cost, err := game.ParseCost("{1}")
		if err != nil {
			t.Fatal(err)
		}
		if got := pool.CanPayFor(cost, 0, spend); got != tc.want {
			t.Errorf("%s pays an effect's {1}: %v, want %v", tc.tag, got, tc.want)
		}
	}
}
