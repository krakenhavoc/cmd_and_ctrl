package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestBurnPairPosition10217 pins judged147's window (seed 14710803, round
// 5, seq 178) for burn_pair_kill.go: Wild Slash and Incinerate in hand
// and the signature Lightning Bolt in the command zone, across from a
// fresh Kalonian Hydra 4/4 that none of them kills alone. With Chandra's
// loyalty abilities taken out of the window (she has used one), the bot
// starts the kill with a burn spell at the Hydra; with ReleaseMarkedKills
// off it casts Hellrider, as the logged game did.
func TestBurnPairPosition10217(t *testing.T) {
	pos := issue7652Position(t, "judged-6c1160b8-178-s1")
	var moves []legal.Move
	for _, m := range pos.Input.Moves {
		if !strings.HasPrefix(m.Label, "Chandra, Torch of Defiance:") {
			moves = append(moves, m)
		}
	}
	pos.Input.Moves = moves
	r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results[0]
	if !strings.HasSuffix(r.Label, "targeting Kalonian Hydra") || !strings.Contains(r.Reason, "two-spell kill") {
		t.Errorf("chose %s (%s), want a burn spell at Kalonian Hydra by the two-spell kill", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.ReleaseMarkedKills = false
	r = Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]
	if r.Label != "Cast Hellrider" {
		t.Errorf("ReleaseMarkedKills off: chose %s (%s), want Cast Hellrider", r.Label, r.Reason)
	}
}
