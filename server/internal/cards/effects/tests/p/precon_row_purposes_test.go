package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// precon_row_purposes_test.go — #7081: two precon rows that declared
// nothing the heuristic prices. Growth Spiral declared only `value`, so
// its draw was priced at nothing (0 of 94 windows, m3c-tricky-terrain);
// Chitterspitter's Squirrel row declared only `makes_blocker`, so #7011's
// token body was not read (0 of 21 windows, two blc precons).

func TestGrowthSpiralDeclaresItsDraw(t *testing.T) {
	spec, ok := effects.Lookup("34bcc217-dd91-45a0-90d7-a94d02f1f317")
	if !ok {
		t.Fatal("Growth Spiral is not registered")
	}
	if spec.Purpose.Draws != 1 || !spec.Purpose.Answers.Has(game.AnswerValue) {
		t.Errorf("Growth Spiral declares %+v, want one draw and `value`", spec.Purpose)
	}
}

func TestChitterspitterDeclaresItsSquirrel(t *testing.T) {
	spec, ok := effects.Lookup("4a338863-d599-46e7-9c30-e11b898ae1b0")
	if !ok || len(spec.Activated) != 1 {
		t.Fatal("Chitterspitter is not registered with one activated row")
	}
	p := spec.Activated[0].Purpose
	if p.Tokens != 1 || p.CreatureTokens != 1 || p.CreatureTokenPower != 1 || p.CreatureTokenToughness != 1 {
		t.Errorf("Chitterspitter's row declares %+v, want one 1/1 creature token", p)
	}
}
