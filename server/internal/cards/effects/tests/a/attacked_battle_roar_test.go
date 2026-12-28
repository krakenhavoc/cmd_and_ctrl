package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// Roar of Resistance names your opponents and planeswalkers they control: a
// creature attacking a battle one of them protects gets nothing.
func TestRoarOfResistanceSkipsACreatureAttackingABattle(t *testing.T) {
	tb := newAtkPermTable(t)
	me := tb.s[0]
	effectstest.B12Push(tb.g, me.ID, "Roar of Resistance", "Enchantment", "a0753b28-e693-4f5b-a4e4-846e933058d3", 0, 0)
	atPlayer, atWalker, atBattle := tb.bear(0), tb.bear(0), tb.bear(0)
	effectstest.AttackInDeclareAttackers(t, tb.g, map[uuid.UUID]uuid.UUID{atPlayer: tb.s[1].ID, atWalker: tb.walker, atBattle: tb.battle})
	effectstest.LockInAttacks(t, tb.g)
	effectstest.B06AddMana(me, "R", "R")
	effectstest.PassPriorityAroundTable(t, tb.g)
	effectstest.AnswerPayUnless(t, tb.g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, tb.g)
	for what, c := range map[string]struct {
		id   uuid.UUID
		want int
	}{"a player": {atPlayer, 4}, "a planeswalker": {atWalker, 4}, "a battle": {atBattle, 2}} {
		if p := effectstest.EffectivePower(t, tb.g, c.id); p != c.want {
			t.Errorf("the creature attacking %s has power %d, want %d", what, p, c.want)
		}
	}
}
