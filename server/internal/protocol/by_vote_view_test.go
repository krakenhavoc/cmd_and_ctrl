package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7777: a sweep the votes decide (Mob Verdict) reaches the wire as
// by_vote, and a sweep without it leaves the field out.
func TestSweepViewCarriesByVote(t *testing.T) {
	v := viewOfPurpose(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2, OpponentsOnly: true, Partial: true, ByVote: true}})
	if v == nil || v.Sweep == nil || !v.Sweep.ByVote {
		t.Fatalf("sweep view = %+v, want ByVote", v)
	}
	raw, _ := json.Marshal(viewOfPurpose(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}}))
	if strings.Contains(string(raw), "by_vote") {
		t.Errorf("a sweep with no vote carries by_vote: %s", raw)
	}
}
