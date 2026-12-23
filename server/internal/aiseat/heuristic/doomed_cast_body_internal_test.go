package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// An anthem on the battlefield can carry a creature past the entering
// damage, and an entry counter does (#7461).
func TestEnteringToughnessCountsAnthemsAndCounters(t *testing.T) {
	st := &state{bf: map[string]*protocol.CardView{
		"lord": {InstanceID: "lord", Anthems: []protocol.AnthemView{{Power: 1, Toughness: 1}}},
	}}
	c := &protocol.CardView{Toughness: 1}
	if got := enteringToughness(st, c, 0); got != 2 {
		t.Errorf("a 1/1 beside a +1/+1 anthem enters at %d toughness, want 2", got)
	}
	ec := []protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}
	c.Purpose = &protocol.PurposeView{EntryCounters: &ec}
	if got := enteringToughness(st, c, 3); got != 5 {
		t.Errorf("with X = 3 +1/+1 counters it enters at %d, want 5", got)
	}
}
