package game

import (
	"testing"

	"github.com/google/uuid"
)

// mana_restriction_second_spell_test.go — S82 seam S9-01 (#6479): "Spend
// this mana only to cast your second spell in a turn" admits a cast that
// is its payer's second spell this turn, and nothing else.
func TestManaRestrictSecondSpellThisTurn(t *testing.T) {
	tok := []string{ManaRestrictSecondSpellThisTurn}
	for _, tc := range []struct {
		ctx  ManaSpendContext
		want bool
	}{
		{ManaSpendContext{Purpose: SpendPurposeCast, SpellNumber: 2}, true},
		{ManaSpendContext{Purpose: SpendPurposeCast, SpellNumber: 1}, false},
		{ManaSpendContext{Purpose: SpendPurposeCast, SpellNumber: 3}, false},
		{ManaSpendContext{Purpose: SpendPurposeCast}, false},
		{ManaSpendContext{Purpose: SpendPurposeActivate, SpellNumber: 2}, false},
	} {
		if got := tc.ctx.allows(tok); got != tc.want {
			t.Errorf("%+v allows = %v, want %v", tc.ctx, got, tc.want)
		}
	}

	g := NewGame()
	p := uuid.New()
	g.SpellsCastThisTurn = map[uuid.UUID]CastTally{p: {Total: 1}}
	ctx := g.WithSpellNumberForEffect(ManaSpendContext{Purpose: SpendPurposeCast, Payer: p})
	if ctx.SpellNumber != 2 {
		t.Errorf("after one spell the next is number %d, want 2", ctx.SpellNumber)
	}
	if got := g.WithSpellNumberForEffect(ManaSpendContext{Purpose: SpendPurposeActivate, Payer: p}).SpellNumber; got != 0 {
		t.Errorf("an activation was stamped %d", got)
	}
}
