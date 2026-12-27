package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A player who concedes during somebody else's turn triggers "whenever a
// player loses the game" at once: the ability is on the stack before
// anybody passes (CR 603.3), above a spell that was already there.
func TestConcedingOnAnotherTurnPutsTheLossTriggerOnTheStack(t *testing.T) {
	const bloodTyrant = "ac74bd52-a450-486f-8161-816fd8d966d0"
	for _, respond := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, leaver := g.Seats[0], g.Seats[3]
		tyrant := effectstest.CastHoldCreature(t, g, "Blood Tyrant", "Creature — Vampire", bloodTyrant, 5, 5)
		effectstest.PassPriorityAroundTable(t, g)
		var spell uuid.UUID
		if respond {
			spell = effectstest.CastCatalogSpell(t, g, "Tempt with Discovery", "Sorcery", effectstest.B07TemptWithDiscoveryOracle, nil)
		}
		step := g.Turn.Step
		if err := g.Concede(leaver.ID); err != nil {
			t.Fatal(err)
		}
		if g.Turn.Step != step || g.Turn.PriorityHolder != 0 {
			t.Fatalf("respond=%v: the concession moved the turn to %v, seat %d", respond, g.Turn.Step, g.Turn.PriorityHolder)
		}
		var trigger *game.StackItem
		for _, it := range g.StackMeta {
			if it.SourceCardID == tyrant {
				trigger = it
			}
		}
		if trigger == nil || trigger.Controller != me.ID {
			t.Fatalf("respond=%v: Blood Tyrant's trigger is not on the stack", respond)
		}
		for range 3 {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		c, ok := g.LookupCardForEffect(tyrant)
		if !ok || c.Counters["+1/+1"] != 5 {
			t.Errorf("respond=%v: Blood Tyrant has %v after one round of passes, want five +1/+1 counters", respond, c.Counters)
		}
		if respond && !g.Stack.Contains(spell) {
			t.Error("the spell under the trigger resolved first")
		}
	}
}
