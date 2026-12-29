package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestLethalSaveKeepsLifePosition10022 pins #10022's window (look25's
// seed 2525000, round 8, replayed on develop): at 5 life against an
// exactly lethal attack the bot casts Aetherize, not Sphinx's Revelation
// for X=4 (Config.LethalSaveKeepsLife). It is missed with the switch
// off. At 20 life the same attack is not lethal, and the switch changes
// nothing.
func TestLethalSaveKeepsLifePosition10022(t *testing.T) {
	const id = "judged-00b62ff3-1391-s2"
	off := func(c *heuristic.Config) { c.LethalSaveKeepsLife = false }
	check7652(t, issue7652Position(t, id), off)

	pos := issue7652Position(t, id)
	for i := range pos.Input.View.Seats {
		if pos.Input.View.Seats[i].ID == pos.Input.Seat.String() {
			pos.Input.View.Seats[i].Life = 20
		}
	}
	cfg := heuristic.DefaultConfig()
	on := Run(t.Context(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	off(&cfg)
	base := Run(t.Context(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	if on.Label != base.Label {
		t.Errorf("at 20 life the switch changed the move: on %s (%s), off %s (%s)", on.Label, on.Reason, base.Label, base.Reason)
	}
}
