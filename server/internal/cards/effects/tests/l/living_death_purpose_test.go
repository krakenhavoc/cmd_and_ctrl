package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6923: Living Death declares its swap, a Sweep that sacrifices every
// creature and the return of every graveyard's creature cards.
func TestLivingDeathDeclaresItsSwap(t *testing.T) {
	p := game.CardPurposeOf(game.Card{OracleID: "9e6a3df4-67a3-452e-a6ef-f04dbadb21ef"})
	if !p.ReturnsGraveyardCreatures {
		t.Error("Living Death does not declare ReturnsGraveyardCreatures")
	}
	if p.Sweep.How != game.SweepSacrifice || p.Sweep.Matches != game.SweepCreatures || p.Sweep.Partial {
		t.Errorf("Living Death's sweep is %+v, want every creature sacrificed", p.Sweep)
	}
}
