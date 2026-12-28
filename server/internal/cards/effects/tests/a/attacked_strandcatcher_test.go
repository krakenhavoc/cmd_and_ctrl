package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dimir Strandcatcher counts the opponents being attacked as it resolves,
// not one attacked in an earlier combat of the turn.
func TestDimirStrandcatcherCountsOnlyThisCombat(t *testing.T) {
	tb := newAtkPermTable(t)
	g, me := tb.g, tb.s[0]
	effectstest.B12Push(g, me.ID, "Dimir Strandcatcher", "Creature — Bird Rogue", "4689206f-7907-46fb-82a7-2716687a58fc", 2, 3)
	first, second := tb.bear(0), tb.bear(0)
	effectstest.AttackInDeclareAttackers(t, g, map[uuid.UUID]uuid.UUID{first: tb.s[1].ID})
	g.WithWriteLock(func() {
		if err := effects.ExtraCombatAfterThisPhase().Apply(effects.NewContext(g, &game.StackItem{Controller: me.ID})); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.LockInAttacks(t, g)
	if n := strandcatcherSurveils(t, g, me); n != 1 {
		t.Fatalf("first combat: surveil %d, want 1", n)
	}
	for i := 0; i < 40 && !(g.Turn.Step == game.StepDeclareAttackers && g.Turn.PhaseOrdinal >= 2); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.DeclareAttacker(second, tb.s[2].ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	if n := strandcatcherSurveils(t, g, me); n != 1 {
		t.Errorf("second combat: surveil %d, want 1", n)
	}
}

// strandcatcherSurveils resolves the attack trigger and answers its surveil
// into the graveyard, and is how many cards were looked at.
func strandcatcherSurveils(t *testing.T, g *game.Game, p *game.Player) int {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceSurveil)
	if c == nil {
		return 0
	}
	ids := append([]uuid.UUID(nil), c.ScryCards...)
	if err := g.ResolveSurveil(c.ID, p.ID, ids, nil); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return len(ids)
}
