package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tuck_sweeps_test.go — #8396: Terminus and Hallowed Burial put every
// creature on the bottom of its owner's library, and declare it as an
// exile sweep of every creature (#8148's Terminus, End of the Line), so
// the bot prices its own cast by the boards and sees an opponent's on
// the stack. Before, both declared nothing and the bot miracled its own
// Terminus at a flat +2.40 with 18 creatures against 4 (seed 1511004).
func TestTuckSweepsDeclareTheirSweep(t *testing.T) {
	for name, oracle := range map[string]string{
		"Terminus":        "3dd196b6-a85a-4e3e-bb57-ec34241f8117",
		"Hallowed Burial": "dcaaddee-00b1-495c-9161-40c91c900aac",
	} {
		p := game.CardPurposeOf(game.Card{OracleID: oracle})
		if p.Sweep.Matches != game.SweepCreatures || p.Sweep.How != game.SweepExile {
			t.Errorf("%s declares sweep %+v, want an exile of every creature", name, p.Sweep)
		}
	}
}
